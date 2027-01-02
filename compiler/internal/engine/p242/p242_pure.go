package p242

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p241"
	"unsafe"
)

func Fn135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var al, b, am, an, x, c, f, ao, g, p, ap, y, z, A, aq, ar int32
	var B, h, as, i, q, at, C, D, E, au, av, F, j, aw, k, r int32
	var ax, G, H, I, ay, az, J, l, aA, n, s, aB, K, L, N, aC int32
	var aD, t, aE, aF, aG, aH, aI, u, aJ, aK, aL, aM, aN, aO, aP int32
	var d, aQ, aR, aS, aT, O, P, aU, aV, aW, aX, v, aY, aZ, a0, a1 int64
	var a2, a3, a4, Q, R, a5, a6, a7, a8, a9, ba, S, T, bb, bc, bd int64
	var be, bf, bg, U, V, bh, bi, W, bj, bk, bl, bm, bn, bo, X, Y int64
	var Z, o, bp, bq, br, bs, bt, bu, bv, bw, bx, aa, ab, by, bz, bA int64
	var bB, bC, bD, ac, e, ad, ae, af, ag, bE, bF int64
	var bG, bH, bI, bJ, bK, ah, ai, bL, bM, bN, bO, bP, bQ, bR, aj, ak float64
	var w, bS float64
	al = m.G0
	b = al - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+608)) < 131073 {
		goto b
	}
	Fn8678(m, b+608)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bG = *(*float64)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 7 {
		goto k
	}
	f = x
l:
	if f == 0 {
		g = x
		goto m
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ao
m:
	if g == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[2])))
	if int32(uint32(p)>>16) != g {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	y = c + ap
	z = p & 65535
	A = z << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aR
	bH = *(*float64)(unsafe.Add(a, uint32(y+A+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bH
n:
	O = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = O
	bI = *(*float64)(unsafe.Add(a, uint32(l5)))
	ar = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bI))))
	if 1 < uint32(ar) {
		t = l4
		goto d
	}
	B = 0
	bJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU == 7 {
		goto o
	}
	h = B
p:
	if h == 0 {
		i = B
		goto q
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = as
q:
	if i == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[3])))
	if int32(uint32(q)>>16) != i {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	C = c + at
	D = q & 65535
	E = D << 3
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aV
	bK = *(*float64)(unsafe.Add(a, uint32(C+E+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bK
r:
	v = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	aY = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aY
	if 1 < uint64(v+-1) {
		goto s
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto f
	}
g:
	ac = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ac
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	ad = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ad
	ae = 4692129725089316864
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	ag = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	Fn9125(m, b+496, b+272, b+256, b+240, b+224)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bF
	Fn10015(m, b+208)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	f = base.I32_trunc_sat_f64_u(bG)
	goto l
c:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aT
	Fn9162(m, b+512, b+384, 151160, 4360200)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto n
d:
	bd = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = be
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aE != 72 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	bP = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bP))))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(aF)
	u = b + 560
h:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	bR = *(*float64)(unsafe.Add(a, uint32(u)))
	aj = base.F64_add(bR, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aj
	ak = aj
u:
	w = ak
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if aJ != 7 {
		goto w
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.I32_trunc_sat_f64_u(bS) == 0 {
		goto x
	}
w:
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bo
	Fn10157(m, b+512, b+128, 3152, 4360632)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Z
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = w
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	br = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	bt = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	Fn9933(m, b+512, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bx
	Fn10157(m, b+512, b+32, 487968, 4360704)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aa
	w = base.F64_add(w, float64(-1))
	goto v
o:
	h = base.I32_trunc_sat_f64_u(bJ)
	goto p
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aX
	Fn9162(m, b+512, b+368, 151160, 4360272)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto r
f:
	F = 0
	bL = *(*float64)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a1 == 7 {
		goto y
	}
	j = F
z:
	if j == 0 {
		k = F
		goto A
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aw
A:
	if k == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[4])))
	if int32(uint32(r)>>16) != k {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	G = c + ax
	H = r & 65535
	I = H << 3
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a2
	bM = *(*float64)(unsafe.Add(a, uint32(G+I+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bM
B:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	Fn10157(m, b+528, b+320, 487968, 4360416)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a6
	J = 0
	bN = *(*float64)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 7 {
		goto C
	}
	l = J
D:
	if l == 0 {
		n = J
		goto E
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aA
E:
	if n == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[5])))
	if int32(uint32(s)>>16) != n {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	K = c + aB
	L = s & 65535
	N = L << 3
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a8
	bO = *(*float64)(unsafe.Add(a, uint32(K+N+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bO
F:
	S = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	Fn10157(m, b+512, b+288, 3152, 4360560)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bc
	t = b + 528
	goto d
s:
	if v == 0 {
		goto g
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a0
	av = Fn10003(m, b+352)
	a = m.M
	if av == 0 {
		goto g
	}
	goto f
y:
	j = base.I32_trunc_sat_f64_u(bL)
	goto z
i:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a4
	Fn9162(m, b+512, b+336, 151160, 4360344)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto B
C:
	l = base.I32_trunc_sat_f64_u(bN)
	goto D
j:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	Fn9162(m, b+512, b+304, 151160, 4360488)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto F
t:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	Fn9872(m, b+560, b+192)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if base.I32_wrap_i64(U) != 4 {
		goto G
	}
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	bh = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	W = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	Fn9070(m, b+544, 1, b+160, b+144)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ak = bQ
	goto u
G:
	if U == 1 {
		u = b + 560
		goto h
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	Fn9067(m, b+512, b+176)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	u = b + 512
	goto h
x:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aN == 0 {
		goto H
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bB
	Fn10004(m, l0, b+16, b)
	a = m.M
I:
	m.G0 = b + 2656
	return
H:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
	goto I
}
func Fn607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ae, b, af, ag, y, c, e, ah, f, p, ai, z, A, B, aj, C int32
	var g, ak, h, q, al, D, E, F, am, an, G, i, ao, j, r, ap int32
	var H, I, J, aq, ar, as, at, K, k, au, l, s, av, L, N, O int32
	var aw, ax, t, ay, az, aA, aB, aC, P, n, aD, o, u, aE, Q, R int32
	var S, aF, aG, aH int32
	var d, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, T, U, aS, aT, aU int64
	var aV, V, W, X, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, Y, bb, Z, aa, bc, bd, v, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, ab, bn, bo, ac, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, w, x, bz, bA, bB, bC, bD, bE, ad int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS float64
	ae = m.G0
	b = ae - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(af-(b+624)) < 131073 {
		goto b
	}
	Fn8678(m, b+624)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	y = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aI == 7 {
		goto l
	}
	e = y
m:
	if e == 0 {
		f = y
		goto n
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ah
n:
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[6])))
	if int32(uint32(p)>>16) != f {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	z = c + ai
	A = p & 65535
	B = A << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aJ
	bG = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bG
o:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aN
	C = 0
	bH = *(*float64)(unsafe.Add(a, uint32(l1)))
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aO == 7 {
		goto p
	}
	g = C
q:
	if g == 0 {
		h = C
		goto r
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ak
r:
	if h == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[7])))
	if int32(uint32(q)>>16) != h {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	D = c + al
	E = q & 65535
	F = E << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aP
	bI = *(*float64)(unsafe.Add(a, uint32(D+F+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bI
s:
	T = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	Fn10157(m, b+560, b+384, 125312, 3046200)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	G = 0
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto t
	}
	i = G
u:
	if i == 0 {
		j = G
		goto v
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ao
v:
	if j == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[8])))
	if int32(uint32(r)>>16) != j {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	H = c + ap
	I = r & 65535
	J = I << 3
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aT
	bK = *(*float64)(unsafe.Add(a, uint32(H+J+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bK
w:
	V = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	Fn10157(m, b+528, b+352, 125312, 3046344)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if aW != 1 {
		goto f
	}
	if X != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	bL = *(*float64)(unsafe.Add(a, uint32(b)+528))
	bM = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_add(bL, bM)
x:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	Fn9874(m, b+608, b+304, b+288, b+272)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	K = 0
	bN = *(*float64)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a7 == 7 {
		goto y
	}
	k = K
z:
	if k == 0 {
		l = K
		goto A
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = au
A:
	if l == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[9])))
	if int32(uint32(s)>>16) != l {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	L = c + av
	N = s & 65535
	O = N << 3
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a8
	bO = *(*float64)(unsafe.Add(a, uint32(L+O+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bO
B:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Y
	bb = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bb
	if base.I32_wrap_i64(Y) == 0 {
		goto C
	}
	Z = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aa
	bc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	Fn8916(m, b+464, b+240, b+224, 1558171334, 3046488)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	be = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = be
	t = base.I32_wrap_i64(v)
	if t == 58 {
		goto h
	}
	if t == 195 {
		goto h
	}
	if t != 67 {
		goto D
	}
h:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bi
	Fn9281(m, b+496, b+208, b+192)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
i:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if aA != 58 {
		goto E
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ab
	bn = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	ac = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	bp = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	Fn9241(m, b+480, b+112, b+96, 1558171334, b+80, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
F:
	P = 0
	bR = *(*float64)(unsafe.Add(a, uint32(l1)))
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bv == 7 {
		goto G
	}
	n = P
H:
	if n == 0 {
		o = P
		goto I
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aD
I:
	if o == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[10])))
	if int32(uint32(u)>>16) != o {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Q = c + aE
	R = u & 65535
	S = R << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bw
	bS = *(*float64)(unsafe.Add(a, uint32(Q+S+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bS
k:
	w = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn9876(m, b+464, b+48, b+32, b+16, b)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		ad = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
		*(*int64)(unsafe.Add(a, uint32(l0))) = ad
		m.G0 = b + 2672
		return
	}
a:
	return
l:
	e = base.I32_trunc_sat_f64_u(bF)
	goto m
c:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aL
	Fn9162(m, b+464, b+416, 45304, 3046056)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto o
p:
	g = base.I32_trunc_sat_f64_u(bH)
	goto q
d:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aR
	Fn9162(m, b+464, b+400, 245536, 3046128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto s
t:
	i = base.I32_trunc_sat_f64_u(bJ)
	goto u
e:
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aV
	Fn9162(m, b+464, b+368, 245536, 3046272)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto w
f:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a0
	Fn9558(m, b+512, b+336, b+320)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto x
y:
	k = base.I32_trunc_sat_f64_u(bN)
	goto z
g:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	Fn9162(m, b+464, b+256, 245536, 3046416)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto B
C:
	Fn10017(m, 42, 96824)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if v != 1 {
		goto J
	}
	if X == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
		bP = *(*float64)(unsafe.Add(a, uint32(b)+512))
		bQ = *(*float64)(unsafe.Add(a, uint32(l3)))
		*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_add(bP, bQ)
		goto i
	}
J:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bm
	Fn9558(m, b+496, b+176, b+160)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto i
E:
	br = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bu
	Fn9166(m, b+480, b+144, 125312, b+128, 3046560, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto F
G:
	n = base.I32_trunc_sat_f64_u(bR)
	goto H
j:
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	Fn9162(m, b+464, b+64, 264992, 3046632)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, b, ah, ai, aj, f, d, ak, e, c, s, al, am, u, g, an int32
	var v, ao, ap, aq, ar, as, at, w, x, au, y, z, av, A, B, aw int32
	var C, D, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var h, aH, aI, E, aJ, aK, aL, F, G, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, H, i, aU, I, J, j, aV, K, L, k, aW, N, O, l, aX int64
	var P, Q, n, aY, R, aZ, a0, t, a1, a2, a3, S, T, o, a4, U int64
	var V, p, W, X, Y, Z, q, aa, ab, ac, r, ad, ae, af int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk float64
	var bl float64
	_ = aj
	ag = m.G0
	b = ag - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ah-(b+752)) < 131073 {
		goto b
	}
	Fn8678(m, b+752)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
	aj = 0
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	d = Fn10114(m, l1, 12)
	a = m.M
	ak = Fn10113(m, f+4693, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + e
	s = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(ak)
	Fn10056(m, d)
	a = m.M
	al = Fn10113(m, f+4695, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(al)
	Fn10056(m, d)
	a = m.M
	am = Fn10113(m, f+4697, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(am)
	Fn10056(m, d)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aI
	u = 2
	Fn9120(m, b+720, u)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	g = e + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	an = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(an)
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	if v != 0 {
		goto d
	}
	ao = Fn10115(m, 535472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(ao)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aL
	Fn9394(m, b+656, b+432, 2325264, b+416)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = F
	G = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = G
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	aO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aP
	Fn9304(m, b+656, b+400, b+384, b+368)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn10113(m, f+4699, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as == 0 {
		goto f
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
	Fn9166(m, b+736, b+352, 6328, b+336, 4458336, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(w)
	x = e + w
	H = int64(*(*uint8)(unsafe.Add(a, uint32(x)+3664)))
	a6 = *(*float64)(unsafe.Add(a, uint32(x)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = H
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	aU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	Fn9881(m, b+656, b+320, b+304)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	I = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = a7
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(y)
	z = e + y
	J = int64(*(*uint8)(unsafe.Add(a, uint32(z)+3680)))
	a8 = *(*float64)(unsafe.Add(a, uint32(z)+3672))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = J
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	aV = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	Fn9881(m, b+656, b+288, b+272)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	K = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = a9
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(A)
	B = e + A
	L = int64(*(*uint8)(unsafe.Add(a, uint32(B)+3696)))
	ba = *(*float64)(unsafe.Add(a, uint32(B)+3688))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = L
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	aW = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aW
	Fn9881(m, b+656, b+256, b+240)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+656))
	N = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = bb
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(C)
	D = e + C
	O = int64(*(*uint8)(unsafe.Add(a, uint32(D)+3712)))
	bc = *(*float64)(unsafe.Add(a, uint32(D)+3704))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = O
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	aX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	Fn9881(m, b+656, b+224, b+208)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+656))
	P = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = bd
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	be = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = be
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	aY = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	Fn9881(m, b+688, b+192, b+176)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if R == 0 {
		goto c
	}
	if R != 7 {
		goto k
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(bf) == 0 {
		goto c
	}
k:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	Fn10157(m, b+656, b+160, 182856, 4458408)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = t
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a1
	bg = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bg
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	Fn10157(m, b+656, b+144, 217552, 4458480)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+656))
	S = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = bh
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bi = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = T
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	Fn9881(m, b+656, b+128, b+112)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = V
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	W = 4692849080571789312
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	Fn9870(m, b+656, b+96, b+80, b+64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+656))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = bj
	if uint32(base.I32_wrap_i64(Y)) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	Z = 4692849286730219520
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Z
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn9329(m, b+656, b+48, b+32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = bk
	if uint32(base.I32_wrap_i64(ab)) < 3 {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	ac = 4692850111363940352
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ac
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9329(m, b+656, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = bl
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto p
	}
	Fn10056(m, d)
	a = m.M
p:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	m.G0 = b + 2800
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(v)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, y, c, e, am, f, p, an, z, A, B, ao, C int32
	var D, g, ap, h, q, aq, E, F, G, ar, as, H, i, at, j, r int32
	var au, I, J, K, av, L, k, aw, l, s, ax, N, O, P, ay, az int32
	var Q, n, aA, o, t, aB, R, S, T, aC, U, u, aD, aE, V, aF int32
	var aG, aH, aI, aJ, aK, aL, aM int32
	var d, aN, aO, aP, aQ, aR, v, aS, aT, aU, aV, w, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, W, X, a9, ba, bb, bc, bd int64
	var be, x, bf, Y, bg, bh, bi, bj, bk, bl, bm, bn, Z, bo, aa, bp int64
	var bq, br, ab, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, ac int64
	var bQ, bR, bS, bT, ad, ae, bU, bV, bW, bX, bY, bZ, af, ag, b0, ah float64
	var ai float64
	aj = m.G0
	b = aj - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+544)) < 131073 {
		goto d
	}
	Fn8678(m, b+544)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	y = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aN == 7 {
		goto m
	}
	e = y
n:
	if e == 0 {
		f = y
		goto o
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = am
o:
	if f == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[13])))
	if int32(uint32(p)>>16) != f {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	z = c + an
	A = p & 65535
	B = A << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	C = z + B + p&65528 + 8
	v = aO
p:
	if v == 0 {
		goto b
	}
	if v != 7 {
		goto q
	}
	bR = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.I32_trunc_sat_f64_u(bR) == 0 {
		goto b
	}
q:
	D = 0
	bS = *(*float64)(unsafe.Add(a, uint32(l3)))
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aS == 7 {
		goto r
	}
	g = D
s:
	if g == 0 {
		h = D
		goto t
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ap
t:
	if h == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[14])))
	if int32(uint32(q)>>16) != h {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	E = c + aq
	F = q & 65535
	G = F << 3
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	bT = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bT
u:
	w = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	aW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aW
	if 1 < uint64(w+-1) {
		goto v
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto g
	}
b:
	V = c + l1
	b0 = *(*float64)(unsafe.Add(a, uint32(V)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = b0
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(V)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	bo = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	Fn10157(m, b+416, b+192, 454896, 4191288)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aa
	bp = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bp
	if base.I32_wrap_i64(aa) != 6 {
		goto w
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
	Fn8778(m, b+400, b+112)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(ab+-1) {
		goto x
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto h
	}
i:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	Fn9881(m, b+464, b+16, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
c:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aM == 0 {
		goto y
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bP
z:
	m.G0 = b + 2592
	return
a:
	return
m:
	e = base.I32_trunc_sat_f64_u(bQ)
	goto n
e:
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aQ
	Fn9162(m, b+416, b+384, 130592, 4190928)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+424))
	C = b + 416
	v = aR
	goto p
r:
	g = base.I32_trunc_sat_f64_u(bS)
	goto s
f:
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aV
	Fn9162(m, b+416, b+368, 430904, 4191000)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto u
g:
	H = 0
	bU = *(*float64)(unsafe.Add(a, uint32(l3)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aZ == 7 {
		goto A
	}
	i = H
B:
	if i == 0 {
		j = H
		goto C
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = at
C:
	if j == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[15])))
	if int32(uint32(r)>>16) != j {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	I = c + au
	J = r & 65535
	K = J << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a0
	bV = *(*float64)(unsafe.Add(a, uint32(I+K+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bV
D:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a4
	L = 0
	bW = *(*float64)(unsafe.Add(a, uint32(l3)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a5 == 7 {
		goto E
	}
	k = L
F:
	if k == 0 {
		l = L
		goto G
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aw
G:
	if l == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[16])))
	if int32(uint32(s)>>16) != l {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	N = c + ax
	O = s & 65535
	P = O << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a6
	bX = *(*float64)(unsafe.Add(a, uint32(N+P+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bX
H:
	W = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = X
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	Fn9878(m, b+496, b+304, b+288)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Q = 0
	bY = *(*float64)(unsafe.Add(a, uint32(l3)))
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bb == 7 {
		goto I
	}
	n = Q
J:
	if n == 0 {
		o = Q
		goto K
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aA
K:
	if o == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[17])))
	if int32(uint32(t)>>16) != o {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	R = c + aB
	S = t & 65535
	T = S << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bc
	bZ = *(*float64)(unsafe.Add(a, uint32(R+T+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bZ
L:
	x = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	bf = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bf
	af = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+480))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if Y != 1 {
		goto M
	}
	if x != 1 {
		goto b
	}
	if base.F64_ne(af, ag) != 0 {
		goto b
	}
	goto c
v:
	if w == 0 {
		goto b
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
	as = Fn10003(m, b+352)
	a = m.M
	if as == 0 {
		goto b
	}
	goto g
A:
	i = base.I32_trunc_sat_f64_u(bU)
	goto B
j:
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a2
	Fn9162(m, b+416, b+336, 430904, 4191072)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto D
E:
	k = base.I32_trunc_sat_f64_u(bW)
	goto F
k:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a8
	Fn9162(m, b+416, b+320, 130592, 4191144)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto H
I:
	n = base.I32_trunc_sat_f64_u(bY)
	goto J
l:
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = be
	Fn9162(m, b+416, b+272, 214592, 4191216)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto L
M:
	U = base.I32_wrap_i64(x)
	u = base.I32_wrap_i64(Y)
	if u&-129 != 67 {
		goto N
	}
	if U&-129 == 67 {
		goto O
	}
N:
	if u != U {
		goto b
	}
	if u != 4 {
		goto P
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	aD = Fn10146(m, b+256, b+240)
	a = m.M
	if aD != 0 {
		goto b
	}
	goto c
O:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	aE = Fn10130(m, b+224, b+208)
	a = m.M
	if aE != 0 {
		goto c
	}
	goto b
P:
	if base.I32_trunc_sat_f64_u(af) != base.I32_trunc_sat_f64_u(ag) {
		goto b
	}
	goto c
w:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bD
	Fn10157(m, b+432, b+176, 96720, 6236592)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bJ
	Fn9870(m, b+480, b+160, b+144, b+128)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
h:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	Fn10157(m, b+448, b+80, 96720, 4191360)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	Fn9870(m, b+464, b+64, b+48, b+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto c
x:
	if ab == 0 {
		goto i
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	aG = Fn10003(m, b+96)
	a = m.M
	if aG == 0 {
		goto i
	}
	goto h
y:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto z
}
func Fn1548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ab, b, ac, ad, f, l, h, c, ae, af, n, ag, ah, o, ai, aj int32
	var ak, al, am, p, an, ao, q, i, ap, aq, ar, j, as, at, au, av int32
	var aw, r, g, ax, ay, s, az, aA, aB, aC int32
	var e, t, u, v, w, d, x, y, z, A, B, aD, aE, aF, C, D int64
	var E, aG, aH, aI, F, G, aJ, aK, aL, aM, aN, aO, H, I, aP, aQ int64
	var aR, aS, J, K, L, aT, aU, aV, aW, aX, aY, aZ, a0, a1, N, O int64
	var a2, a3, a4, a5, P, Q, R, a6, a7, a8, S, T, a9, ba, bb, bc int64
	var U, V, bd, be, bf, W, X, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp int64
	var bq, br, bs, bt, bu, bv, k, Y, Z, aa, bw float64
	ab = m.G0
	b = ab - 2960
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ac-(b+896)) < 131073 {
		goto c
	}
	Fn8678(m, b+896)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	l = 3
	h = Fn10114(m, l2, l)
	a = m.M
	c = f + h
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(t)
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bq
	if uint32(base.I32_wrap_i64(t)) < uint32(l) {
		goto e
	}
	Fn10056(m, h)
	a = m.M
e:
	br = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = br
	u = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto f
	}
	Fn10056(m, h)
	a = m.M
f:
	bs = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bs
	v = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto g
	}
	Fn10056(m, h)
	a = m.M
g:
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = w
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	y = 4680776580337762304
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	Fn9124(m, b+880, b+592, b+576, b+560, b+544)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	n = f + af
	z = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	bt = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bt
	A = 4683347238523502592
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = z
	aD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	aF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aF
	Fn9183(m, b+2944, b+528, b+512, b+496, -1468418294)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	o = f + ah
	C = int64(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	bu = *(*float64)(unsafe.Add(a, uint32(o)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bu
	D = 4687581182924161024
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = C
	aG = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	aI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aI
	Fn9183(m, b+2944, b+480, b+464, b+448, -193379255)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = 4683534705256038400
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	Fn9183(m, b+2944, b+432, b+416, b+400, 1171997276)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	Fn10157(m, b+864, b+384, 45288, 2958216)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = H
	I = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	aP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	Fn9183(m, b+2944, b+368, b+352, b+336, 1558171334)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	p = f + am
	J = int64(*(*uint8)(unsafe.Add(a, uint32(p)+48)))
	bv = *(*float64)(unsafe.Add(a, uint32(p)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bv
	K = 4687581732679974912
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = J
	aT = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = J
	aV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	Fn9183(m, b+2944, b+320, b+304, b+288, 1202380228)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	q = f + ao
	i = int32(*(*uint8)(unsafe.Add(a, uint32(q)+64)))
	k = *(*float64)(unsafe.Add(a, uint32(q)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto h
	}
	Y = float64(0)
	if base.F64_gt(k, Y)|base.F64_lt(k, Y) == 1 {
		goto d
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	as = Fn10113(m, j+1334, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(as)
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = P
	Q = 4686691403139383296
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	Fn1547(m, b+2944, b+192, b+176, b+160)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	S = 4687606196813692928
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	Fn1547(m, b+2944, b+144, b+128, b+112)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn10113(m, j+1335, h)
	a = m.M
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = U
	Z = base.F64_convert_i32_u(av)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = Z
	aw = Fn10113(m, j+1336, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = U
	aa = base.F64_convert_i32_u(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = aa
	r = 3
	Fn9120(m, b+832, r)
	a = m.M
	bw = *(*float64)(unsafe.Add(a, uint32(b)+832))
	g = f + base.I32_trunc_sat_f64_u(bw)
	ax = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ax)
	ay = 1542
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(ay)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = Z
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aa
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	if s != 0 {
		goto i
	}
	az = Fn10115(m, 243552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(az)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	bd = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	Fn9394(m, b+2944, b+96, 2201424, b+80)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
j:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = W
	X = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = X
	bg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	bi = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	Fn9304(m, b+2944, b+64, b+48, b+32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC == 0 {
		goto k
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	Fn10004(m, l0, b+16, b)
	a = m.M
l:
	m.G0 = b + 2960
	return
a:
	return
d:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a1
	Fn10157(m, b+848, b+256, 228608, 2958288)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	O = 4687094923906777088
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	Fn9183(m, b+2944, b+240, b+224, b+208, -1812582609)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
h:
	if i&255 == 0 {
		goto b
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	ap = Fn10003(m, b+272)
	a = m.M
	if ap == 0 {
		goto b
	}
	goto d
i:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(s)
	goto j
k:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto l
}
func Fn1558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aa, b, ab, ac, u, c, h, ad, i, q, ae, v, w, x, af, ag int32
	var ah, y, j, ai, k, r, aj, z, A, B, ak, al, am, C, l, an int32
	var n, s, ao, D, E, F, ap, aq, ar, G, o, as, p, t, at, H int32
	var I, J, au, K, e, L, av, aw, ax, N, f, O, ay, az, g int32
	var d, aA, aB, aC, aD, P, Q, aE, aF, R, aG, aH, aI, aJ, aK, aL int64
	var S, T, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, U, V, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var W, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var X, bJ, bK, bL, bM, bN int64
	var bO, bP, Y, Z, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 float64
	aa = m.G0
	b = aa - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ab-(b+592)) < 131073 {
		goto d
	}
	Fn8678(m, b+592)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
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
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bO = *(*float64)(unsafe.Add(a, uint32(l1)))
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aA == 7 {
		goto i
	}
	h = u
j:
	if h == 0 {
		i = u
		goto k
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ad
k:
	if i == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[19])))
	if int32(uint32(q)>>16) != i {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	v = c + ae
	w = q & 65535
	x = w << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aB
	bP = *(*float64)(unsafe.Add(a, uint32(v+x+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bP
l:
	P = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = P
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aF
	Fn9900(m, b+576, b+384, b+368)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(R+-1) {
		goto m
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+576))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		goto b
	}
	g = b + 576
c:
	bM = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	m.G0 = b + 2640
	return
a:
	return
i:
	h = base.I32_trunc_sat_f64_u(bO)
	goto j
e:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aD
	Fn9162(m, b+448, b+400, 450120, 3990912)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto l
b:
	y = 0
	bQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aI == 7 {
		goto n
	}
	j = y
o:
	if j == 0 {
		k = y
		goto p
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = ai
p:
	if k == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[20])))
	if int32(uint32(r)>>16) != k {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	z = c + aj
	A = r & 65535
	B = A << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aJ
	bR = *(*float64)(unsafe.Add(a, uint32(z+B+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bR
q:
	S = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	Fn10157(m, b+496, b+320, 128016, 3991056)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aQ
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aX
	Fn9933(m, b+544, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aZ
	C = 0
	bS = *(*float64)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a0 == 7 {
		goto r
	}
	l = C
s:
	if l == 0 {
		n = C
		goto t
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = an
t:
	if n == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[21])))
	if int32(uint32(s)>>16) != n {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	D = c + ao
	E = s & 65535
	F = E << 3
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	bT = *(*float64)(unsafe.Add(a, uint32(D+F+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bT
u:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	Fn10157(m, b+448, b+208, 128040, 3991200)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = V
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bf
	Fn9933(m, b+480, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	G = 0
	bU = *(*float64)(unsafe.Add(a, uint32(l1)))
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bg == 7 {
		goto v
	}
	o = G
w:
	if o == 0 {
		p = G
		goto x
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = as
x:
	if p == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[22])))
	if int32(uint32(t)>>16) != p {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	H = c + at
	I = t & 65535
	J = I << 3
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bh
	bV = *(*float64)(unsafe.Add(a, uint32(H+J+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bV
y:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = br
	K = 2
	Fn9120(m, b+464, K)
	a = m.M
	bW = *(*float64)(unsafe.Add(a, uint32(b)+464))
	e = c + base.I32_trunc_sat_f64_u(bW)
	bX = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bX
	bs = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bs)
	bY = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bY
	bt = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bt)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if L != 0 {
		goto z
	}
	av = Fn10115(m, 450352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(av)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	bu = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	Fn9394(m, b+448, b+96, 2265720, b+80)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
A:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	Fn9901(m, b+448, b+64, b+48, b+32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bG
	N = 2
	Fn9120(m, b+512, N)
	a = m.M
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	f = c + base.I32_trunc_sat_f64_u(bZ)
	bH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bH)
	bI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bI)
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = b0
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = b1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if O != 0 {
		goto B
	}
	ay = Fn10115(m, 450384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(ay)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = bL
	Fn9394(m, b+448, b+16, 2265792, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	g = b + 512
	goto c
m:
	if R == 0 {
		goto b
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
	ah = Fn10003(m, b+352)
	a = m.M
	if ah == 0 {
		goto b
	}
	g = b + 576
	goto c
n:
	j = base.I32_trunc_sat_f64_u(bQ)
	goto o
f:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aL
	Fn9162(m, b+448, b+336, 450296, 3990984)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto q
r:
	l = base.I32_trunc_sat_f64_u(bS)
	goto s
g:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a3
	Fn9162(m, b+448, b+224, 450328, 3991128)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto u
v:
	o = base.I32_trunc_sat_f64_u(bU)
	goto w
h:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	Fn9162(m, b+448, b+112, 450120, 3991272)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(L)
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(O)
	g = b + 512
	goto c
}
func Fn1621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ae, b, af, ag, c, e, ah, ai, u, f, aj, g, o, ak, v, w int32
	var x, al, am, y, h, an, i, p, ao, z, A, B, ap, aq, C, j int32
	var ar, k, q, as, D, E, F, at, au, G, l, av, n, r, aw, H int32
	var I, J, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var d, K, aG, aH, aI, L, aJ, aK, aL, aM, aN, aO, aP, aQ, N, O int64
	var P, Q, aR, aS, aT, aU, aV, aW, R, S, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, s, t, T, U, a5, a6, a7, a8, a9, ba, V, W, bb, bc int64
	var X, bd, be, Y, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI, Z int64
	var bJ, aa, ab, bK, bL, bM, bN, bO, bP, bQ, bR, bS, ac, ad float64
	ae = m.G0
	b = ae - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(af-(b+720)) < 131073 {
		goto c
	}
	Fn8678(m, b+720)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e = c + l1
	bJ = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bJ
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	aG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aI
	Fn9870(m, b+608, b+512, b+496, b+480)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(L+-1) {
		goto l
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+608))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) != 1 {
		goto b
	}
d:
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a0
	C = 0
	bO = *(*float64)(unsafe.Add(a, uint32(l3)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a1 == 7 {
		goto m
	}
	j = C
n:
	if j == 0 {
		k = C
		goto o
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = ar
o:
	if k == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[25])))
	if int32(uint32(q)>>16) != k {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	D = c + as
	E = q & 65535
	F = E << 3
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a2
	bP = *(*float64)(unsafe.Add(a, uint32(D+F+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bP
p:
	s = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = s
	T = 4683246083453747200
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	Fn9870(m, b+576, b+320, b+304, b+288)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	G = 0
	bQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a7 == 7 {
		goto q
	}
	l = G
r:
	if l == 0 {
		n = G
		goto s
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = av
s:
	if n == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[26])))
	if int32(uint32(r)>>16) != n {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	H = c + aw
	I = r & 65535
	J = I << 3
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a8
	bR = *(*float64)(unsafe.Add(a, uint32(H+J+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bR
t:
	V = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bc
	Fn9881(m, b+576, b+256, b+240)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	X = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = X
	bS = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bS
	if X != 6 {
		goto u
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = be
	Fn8778(m, b+528, b+144)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(Y+-1) {
		goto v
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto g
	}
h:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	Fn9870(m, b+656, b+32, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
i:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto w
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
x:
	m.G0 = b + 2768
	return
a:
	return
b:
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aM
	u = 0
	bK = *(*float64)(unsafe.Add(a, uint32(l3)))
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aN == 7 {
		goto y
	}
	f = u
z:
	if f == 0 {
		g = u
		goto A
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aj
A:
	if g == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[27])))
	if int32(uint32(o)>>16) != g {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	v = c + ak
	w = o & 65535
	x = w << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aO
	bL = *(*float64)(unsafe.Add(a, uint32(v+x+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bL
B:
	N = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = O
	P = 4683893146046693376
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = N
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aR
	Fn9870(m, b+576, b+432, b+416, b+400)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	y = 0
	bM = *(*float64)(unsafe.Add(a, uint32(l3)))
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aT == 7 {
		goto C
	}
	h = y
D:
	if h == 0 {
		i = y
		goto E
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = an
E:
	if i == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[28])))
	if int32(uint32(p)>>16) != i {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	z = c + ao
	A = p & 65535
	B = A << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aU
	bN = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bN
F:
	R = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	Fn9881(m, b+576, b+368, b+352)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
l:
	if L == 0 {
		goto b
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aK
	ai = Fn10003(m, b+464)
	a = m.M
	if ai != 0 {
		goto d
	}
	goto b
y:
	f = base.I32_trunc_sat_f64_u(bK)
	goto z
j:
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	Fn9162(m, b+576, b+448, 444072, 3918840)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto B
C:
	h = base.I32_trunc_sat_f64_u(bM)
	goto D
k:
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	Fn9162(m, b+576, b+384, 444040, 3918912)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto F
m:
	j = base.I32_trunc_sat_f64_u(bO)
	goto n
e:
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a4
	Fn9162(m, b+576, b+336, 444072, 3918984)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto p
q:
	l = base.I32_trunc_sat_f64_u(bQ)
	goto r
f:
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ba
	Fn9162(m, b+576, b+272, 444040, 3919056)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto t
u:
	br = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bs
	Fn10157(m, b+624, b+224, 96720, 6223776)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bA
	Fn9876(m, b+672, b+208, b+192, b+176, b+160)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto i
g:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	Fn10157(m, b+640, b+112, 96720, 3921000)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	Fn9876(m, b+656, b+96, b+80, b+64, b+48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto i
v:
	if Y == 0 {
		goto h
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bg
	az = Fn10003(m, b+128)
	a = m.M
	if az == 0 {
		goto h
	}
	goto g
w:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto x
}
func Fn1696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var U, b, V, W, s, c, e, X, f, p, Y, t, u, v, Z, aa int32
	var ab, w, g, ac, h, q, ad, x, y, z, ae, A, af, ag, ah, ai int32
	var aj, i, ak, B, al, am, an, j, ao, C, ap, aq, ar, k, l, D int32
	var as, at, n, au, E, av, aw, ax, ay, F, az int32
	var d, aA, aB, aC, aD, G, H, aE, aF, aG, aH, I, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, r, aR, aS, aT, aU, aV, J, aW, aX, aY, aZ int64
	var a0, a1, a2, K, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var L, bf, bg, bh, bi, bj, N, bk, bl, bm, bn, bo, bp, bq, O, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, o, P, bA, bB, bC, bD, bE int64
	var bF, bG, Q, R, bH, bI, S, T, bJ, bK, bL, bM, bN, bO, bP, bQ float64
	var bR float64
	U = m.G0
	b = U - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(V-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	s = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aA == 7 {
		goto j
	}
	e = s
k:
	if e == 0 {
		f = s
		goto l
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = X
l:
	if f == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[29])))
	if int32(uint32(p)>>16) != f {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	t = c + Y
	u = p & 65535
	v = u << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aB
	bG = *(*float64)(unsafe.Add(a, uint32(t+v+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bG
m:
	G = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aH
	Fn9870(m, b+560, b+448, b+432, b+416)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(I+-1) {
		goto n
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+560))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto e
	}
f:
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aL
	w = 0
	bH = *(*float64)(unsafe.Add(a, uint32(l2)))
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aM == 7 {
		goto o
	}
	g = w
p:
	if g == 0 {
		h = w
		goto q
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ac
q:
	if h == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[30])))
	if int32(uint32(q)>>16) != h {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	x = c + ad
	y = q & 65535
	z = y << 3
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	A = x + z + q&65528 + 8
	r = aN
r:
	bI = *(*float64)(unsafe.Add(a, uint32(A)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	aR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	Fn9870(m, b+672, b+368, b+352, b+336)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(J+-1) {
		goto s
	}
	S = *(*float64)(unsafe.Add(a, uint32(l4)))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) != 1 {
		goto b
	}
t:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE
h:
	m.G0 = b + 2752
	return
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(bF)
	goto k
d:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aD
	Fn9162(m, b+576, b+464, 434016, 3717456)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto m
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
n:
	if I == 0 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	ab = Fn10003(m, b+400)
	a = m.M
	if ab == 0 {
		goto f
	}
	goto e
o:
	g = base.I32_trunc_sat_f64_u(bH)
	goto p
g:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aP
	Fn9162(m, b+576, b+384, 433976, 3717528)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	A = b + 576
	r = aQ
	goto r
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ah != 72 {
		goto u
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bJ))+12))
	if ai == 0 {
		goto v
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a1
	Fn10157(m, b+624, b+208, 111680, 3717600)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+672))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	Fn9120(m, b+608, 2)
	a = m.M
	bL = *(*float64)(unsafe.Add(a, uint32(b)+608))
	i = c + base.I32_trunc_sat_f64_u(bL)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(a2)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = bK
	ak = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ak)
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	if B != 0 {
		goto w
	}
	al = Fn10115(m, 434064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(al)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a5
	Fn9394(m, b+576, b+192, 2254848, b+176)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
x:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a8
	Fn9870(m, b+576, b+160, b+144, b+128)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
i:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	ay = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	F = c + ay
	bR = *(*float64)(unsafe.Add(a, uint32(F)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bR
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	P = int64(*(*uint8)(unsafe.Add(a, uint32(F)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	bA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bC
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto h
s:
	if J == 0 {
		goto b
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	ag = Fn10003(m, b+320)
	a = m.M
	if ag != 0 {
		goto t
	}
	goto b
u:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bo
	Fn10157(m, b+576, b+304, 111680, 6214704)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bp
	bO = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bO
	bP = *(*float64)(unsafe.Add(a, uint32(b)+672))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	Fn9120(m, b+592, 2)
	a = m.M
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+592))
	n = c + base.I32_trunc_sat_f64_u(bQ)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(bq)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = bP
	au = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(au)
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if E != 0 {
		goto y
	}
	av = Fn10115(m, 904656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(av)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	br = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bt
	Fn9394(m, b+576, b+288, 3717672, b+272)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
z:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	by = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bw
	Fn9870(m, b+656, b+256, b+240, b+224)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto i
v:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bd
	Fn9120(m, b+624, 2)
	a = m.M
	bM = *(*float64)(unsafe.Add(a, uint32(b)+624))
	j = c + base.I32_trunc_sat_f64_u(bM)
	be = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(be)
	bN = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bN
	ao = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ao)
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	if C != 0 {
		goto A
	}
	ap = Fn10115(m, 434088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(ap)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	bf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	Fn9394(m, b+576, b+112, 2254920, b+96)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
B:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	k = Fn10049(m, ar, 72)
	a = m.M
	l = c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	bi = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	Fn10109(m, k, D, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(k)
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	Fn9301(m, b+576, b+64, b+48)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto i
w:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(B)
	goto x
A:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(C)
	goto B
y:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(E)
	goto z
}
func Fn1819(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var P, a, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, r, i, af, ag, ah, ai, j, aj, ak, al, am, an, ao, s, t int32
	var e, u, k, ap, aq, ar, v, as, at, au, av, aw, ax int32
	var c, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, w, aI, x, aJ, aK int64
	var aL, g, aM, aN, aO, aP, y, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, z, A, B, C, D, E, a0, a1, F, a2, a3, a4, a5, l, a6 int64
	var a7, a8, a9, ba, bb, bc, G, bd, f, be, n, H, bf, bg, o, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, I, bB, bC int64
	var bD, J, bE, h, bF, K, d, bG, bH, p, bI, bJ, bK, L, bL, q float64
	var N, O float64
	P = m.G0
	a = P - 2736
	m.G0 = a
	if 33030144 <= uint32(a+672) {
		goto g
	}
	Q = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(Q-(a+672)) < 131073 {
		goto g
	}
	Fn8678(m, a+672)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	ay = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = az
	Fn10157(m, a+656, a+480, 139696, 6153864)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aB
	T = Fn10129(m, a+464, 285544, 3)
	b = m.M
	if T == 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aD
	Fn10157(m, a+640, a+448, 139696, 6153936)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aF
	V = Fn10129(m, a+432, 285544, 3)
	b = m.M
	if V == 0 {
		goto b
	}
	aG = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aH
	Fn10157(m, a+2720, a+416, 623672, 6154008)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = w
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aI
	if base.I32_wrap_i64(w) != 72 {
		goto m
	}
	x = 1
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = x
	X = *(*int32)(unsafe.Add(b, _consts[1]))
	bD = *(*float64)(unsafe.Add(b, uint32(a)+640))
	Y = *(*int32)(unsafe.Add(b, uint32(X+base.I32_trunc_sat_f64_u(bD))))
	J = base.F64_convert_i32_u(Y)
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = J
	g = x
	h = J
n:
	aM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aN
	Fn10157(m, a+608, a+384, 623672, 6154080)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(a)+616))
	if ab != 72 {
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = 1
	ac = *(*int32)(unsafe.Add(b, _consts[1]))
	bF = *(*float64)(unsafe.Add(b, uint32(a)+608))
	ad = *(*int32)(unsafe.Add(b, uint32(ac+base.I32_trunc_sat_f64_u(bF))))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = base.F64_convert_i32_u(ad)
p:
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = g
	y = *(*int64)(unsafe.Add(b, uint32(a)+600))
	K = *(*float64)(unsafe.Add(b, uint32(a)+592))
	if g != 1 {
		goto q
	}
	if y != 1 {
		goto b
	}
	if base.F64_eq(h, K) != 0 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	m.G0 = a + 2736
	return
a:
	return
m:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aK
	Fn9872(m, a+624, a+400)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+632))
	bE = *(*float64)(unsafe.Add(b, uint32(a)+624))
	g = aL
	h = bE
	goto n
o:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aP
	Fn9872(m, a+592, a+368)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto p
c:
	aY = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aZ
	Fn10157(m, a+2720, a+288, 623672, 6154152)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = A
	B = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = C
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = D
	E = 7
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = z
	Fn8869(m, a+576, a+272, a+256, a+240)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	d = float64(0)
r:
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = d
	a0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a1
	Fn10157(m, a+2720, a+224, 623672, 6154224)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = F
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = a2
	if base.I32_wrap_i64(F) != 72 {
		goto s
	}
	bG = *(*float64)(unsafe.Add(b, uint32(a)+624))
	ak = *(*int32)(unsafe.Add(b, uint32(j+base.I32_trunc_sat_f64_u(bG))))
	l = 1
	p = base.F64_convert_i32_u(ak)
t:
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = l
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = p
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	if a6 != 1 {
		goto h
	}
	if l != 1 {
		goto h
	}
	bI = *(*float64)(unsafe.Add(b, uint32(a)+640))
	if base.F64_lt(bI, p) != 0 {
		goto i
	}
	goto b
q:
	r = base.I32_wrap_i64(y)
	i = base.I32_wrap_i64(g)
	if i&-129 != 67 {
		goto u
	}
	if r&-129 == 67 {
		goto v
	}
u:
	if i != r {
		goto b
	}
	if i != 4 {
		goto w
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aT
	af = Fn10146(m, a+352, a+336)
	b = m.M
	if af == 0 {
		goto c
	}
	goto b
w:
	if base.I32_trunc_sat_f64_u(h) != base.I32_trunc_sat_f64_u(K) {
		goto b
	}
	goto c
v:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aX
	ag = Fn10130(m, a+320, a+304)
	b = m.M
	if ag == 0 {
		goto b
	}
	goto c
s:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = a4
	Fn9872(m, a+2720, a+208)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	bH = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	l = a5
	p = bH
	goto t
i:
	bb = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bc
	Fn10157(m, a+2720, a+160, 623672, 6154296)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = G
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = d
	s = base.I32_wrap_i64(G)
	if s != 72 {
		goto x
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto j
	}
	e = base.I32_trunc_sat_f64_u(d)
y:
	if 2147483646 < uint32(e) {
		goto k
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto k
	}
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+608))
	u = base.I32_trunc_sat_f64_u(bJ)
	k = j + u
	ap = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(ap) <= uint32(e) {
		goto d
	}
	aq = *(*int32)(unsafe.Add(b, uint32(k)+8))
	if uint32(aq) <= uint32(e) {
		goto d
	}
	ar = *(*int32)(unsafe.Add(b, uint32(k)+4))
	f = *(*int64)(unsafe.Add(b, uint32(j+ar+e<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto z
	}
	o = 1
	q = base.F64_reinterpret_i64(f)
l:
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = o
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = q
e:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bA
	Fn9886(m, a+496, a+32, a+16)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+504))
	if 1 < uint64(I+-1) {
		goto A
	}
	N = *(*float64)(unsafe.Add(b, uint32(a)+496))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto f
	}
	goto b
h:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ba
	am = Fn10149(m, a+192, a+176)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != -1 {
		goto b
	}
	goto i
x:
	if s&-129 != 67 {
		goto B
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bo
	Fn9060(m, a+2720, a+112, a+96)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bq
	goto e
j:
	if base.F64_gt(d, float64(0)) != 0 {
		goto C
	}
	t = 0
D:
	e = t
	goto y
C:
	t = -1
	goto D
k:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bk
	Fn9878(m, a+560, a+80, a+64)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto e
d:
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = base.F64_convert_i32_u(u)
	H = 72
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = H
	bf = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bf
	Fn9424(m, a+2720, a+48, e)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	bL = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	o = bg
	q = bL
	goto l
z:
	if f&4398046511104 == 0 {
		goto E
	}
	v = a + 2720
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	be = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	bK = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	n = be
	L = bK
F:
	if base.I32_wrap_i64(n) != 0 {
		o = n
		q = L
		goto l
	}
	goto d
E:
	n = int64(uint64(f)>>43) & 255
	L = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto F
B:
	br = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bu
	Fn9878(m, a+2720, a+144, a+128)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bw
	goto e
f:
	d = base.F64_add(d, float64(1))
	goto r
A:
	if I == 0 {
		goto b
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a))) = bC
	ax = Fn10003(m, a)
	b = m.M
	if ax == 0 {
		goto b
	}
	goto f
	goto f
}
func Fn1992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, f, j, I, J, K, L, N, O, P, k, Q, R int32
	var S, T, U, V, W, l, g, X, n, d, Y, Z, o, aa, ab, p int32
	var e, ac, q, ad, ae, af int32
	var c, r, ag, ah, ai, aj, ak, s, al, am, t, an, ao, ap, aq, ar int64
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, u, v, h, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, w, x, i, y, a6 int64
	var a7, a8, a9, ba, bb, z, bc, bd, be, bf, bg, A, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, B int64
	var bs, C, D, bt, bu, E, bv, bw, bx, by, bz float64
	F = m.G0
	b = F - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+800)) < 131073 {
		goto c
	}
	Fn8678(m, b+800)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	c = 0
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	j = f + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1120)))
	bs = *(*float64)(unsafe.Add(a, uint32(j)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
	ag = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	Fn10157(m, b+768, b+368, 487464, 5009712)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	Fn10157(m, b+576, b+352, 128016, 5009784)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+576))
	s = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if s != 1 {
		goto g
	}
	if base.F64_eq(C, float64(0)) != 0 {
		goto d
	}
b:
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ao
	Fn10157(m, b+736, b+320, 128040, 5009928)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	Fn10157(m, b+704, b+304, 128016, 5010000)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if at != 1 {
		goto e
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if au != 1 {
		goto e
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+736))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+704))
	k = base.F64_gt(bt, bu)
h:
	E = base.F64_convert_i32_u(k)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = E
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	Fn10157(m, b+720, b+256, 128016, 5010072)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if aB&4294967167 != 67 {
		goto j
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aD
k:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	Fn10157(m, b+688, b+224, 128040, 5010144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if aK&4294967167 != 67 {
		goto l
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aM
m:
	u = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = v
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4693971956821655552
	aP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4687607021447413760
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 4672774884466622464
	Fn10143(m, b+576, 5, b+496)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	bv = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	Fn1976(m, b+656, l1, b+192)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if aU&4294967167 != 67 {
		goto n
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aW
o:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a1&4294967167 != 67 {
		goto p
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a3
q:
	w = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = x
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = y
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4693863861084749824
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	l = b + 576
	Fn10143(m, l, 5, b+416)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	bw = *(*float64)(unsafe.Add(a, uint32(b)+576))
	g = Fn10106(m, 0, 2)
	a = m.M
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	Fn10157(m, l, b+144, 128032, 5010216)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+576))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	n = 3
	Fn9120(m, b+608, n)
	a = m.M
	by = *(*float64)(unsafe.Add(a, uint32(b)+608))
	d = f + base.I32_trunc_sat_f64_u(by)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(bb)
	Y = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(Y)
	Z = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bx
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	if o != 0 {
		goto r
	}
	aa = Fn10115(m, 666480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(aa)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	bc = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	Fn9394(m, b+576, b+128, 2422680, b+112)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
s:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	Fn10112(m, g, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+g))) = 1
	p = 3
	Fn9120(m, b+592, p)
	a = m.M
	bz = *(*float64)(unsafe.Add(a, uint32(b)+592))
	e = f + base.I32_trunc_sat_f64_u(bz)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aR)
	ac = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bv
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bw
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(g)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	if q != 0 {
		goto t
	}
	ad = Fn10115(m, 666520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(ad)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	bh = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	Fn9394(m, b+576, b+80, 2422752, b+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
u:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	Fn9876(m, b+576, b+48, b+32, b+16, b)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		B = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
		*(*int64)(unsafe.Add(a, uint32(l0))) = B
		m.G0 = b + 2848
		return
	}
a:
	return
f:
	E = float64(1)
	goto i
d:
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	Fn10157(m, b+576, b+336, 128040, 5009856)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+576))
	t = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if t == 1 {
		goto v
	}
	if base.I32_wrap_i64(t) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(D) != 0 {
		goto b
	}
	goto f
g:
	if base.I32_wrap_i64(s) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(C) != 0 {
		goto b
	}
	goto d
v:
	if base.F64_eq(D, float64(0)) != 0 {
		goto f
	}
	goto b
e:
	av = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	O = Fn10149(m, b+288, b+272)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = base.B2i32(O == 1)
	goto h
j:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aF
	Fn9072(m, b+576, b+240)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto k
l:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	Fn9072(m, b+576, b+208)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto m
n:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	Fn9072(m, b+576, b+176)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto o
p:
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a5
	Fn9072(m, b+576, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(q)
	goto u
}
func Fn2619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, O, P, o, e, d, p, Q, R, S, T, U, V int32
	var W, X, Y, Z, q, aa, ab, ac, ad, ae, af, r, s, ag, ah, ai int32
	var g, t, aj, ak, al int32
	var c, am, an, j, ao, ap, u, aq, ar, as, at, au, av, aw, v, ax int64
	var ay, az, aA, aB, aC, aD, aE, aF, k, aG, aH, aI, w, aJ, aK, aL int64
	var aM, x, y, z, A, f, B, C, aN, aO, aP, aQ, aR, aS, l, aT int64
	var h, aU, aV, D, aW, aX, aY, aZ, a0, a1, a2, a3, a4, E, i, a5 int64
	var a6, F, a7, a8, a9, ba, bb, G, bc, H, bd, be, bf, bg, bh, bi int64
	var bj, I int64
	var n, J, bk, bl, bm, bn, bo, bp, bq, br, bs, bt float64
	K = m.G0
	b = K - 2864
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+800)) < 131073 {
		goto c
	}
	Fn8678(m, b+800)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	c = 0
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
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	Fn10157(m, b+2848, b+496, 312776, 5566416)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	j = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = n
	if 1 < uint64(j+-1) {
		goto h
	}
	J = float64(0)
	if base.F64_gt(n, J)|base.F64_lt(n, J) == 1 {
		goto d
	}
e:
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	Fn10157(m, b+768, b+144, 137896, 5566776)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if E == 0 {
		goto f
	}
	if E != 7 {
		goto i
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.I32_trunc_sat_f64_u(bq) == 0 {
		goto f
	}
i:
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	g = af
b:
	t = g + l1
	G = int64(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[37]))))
	bs = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	bc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	Fn10157(m, b+2848, b+64, 127168, 5566920)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bt
	H = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = H
	bd = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	bf = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	Fn9876(m, b+2848, b+48, b+32, b+16, b)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		I = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
		*(*int64)(unsafe.Add(a, uint32(l0))) = I
		m.G0 = b + 2864
		return
	}
a:
	return
j:
	Fn10017(m, 42, 96824)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = 8
	Fn9120(m, b+768, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+768))
	d = e + base.I32_trunc_sat_f64_u(bk)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 72340172838076673
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 4620693217682128896
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	if p != 0 {
		goto k
	}
	Q = Fn10115(m, 751504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(Q)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	aq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	Fn9394(m, b+2848, b+464, 2496264, b+448)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
l:
	at = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	Fn10157(m, b+2848, b+432, 312776, 5566488)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = v
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ax
	if base.I32_wrap_i64(v) != 1 {
		goto m
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	Fn9290(m, b+2848, b+384, b+368)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
n:
	k = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k
	aG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aG
	if base.I32_wrap_i64(k) != 0 {
		goto g
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.I32_trunc_sat_f64_u(bm) != 0 {
		goto g
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	Fn10157(m, b+2848, b+256, 312776, 5566560)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	w = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = bn
	if w&4294967167 != 67 {
		goto o
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aK
p:
	x = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 4694703269493080064
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = 4683926956029247488
	Fn10143(m, b+720, 3, b+608)
	a = m.M
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = A
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	C = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	aN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	Fn9118(m, b+592, b+224, b+208, b+192, b+176)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	Fn10015(m, b+160)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if j == 0 {
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ap
	P = Fn10003(m, b+480)
	a = m.M
	if P == 0 {
		goto e
	}
	goto d
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(p)
	goto l
m:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aF
	Fn9290(m, b+2848, b+416, b+400)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto n
g:
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	Fn10157(m, b+2848, b+352, 137896, 5566632)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = l
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aT
	if l == 0 {
		goto q
	}
	if l != 7 {
		g = e
		goto b
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.I32_trunc_sat_f64_u(bo) != 0 {
		g = e
		goto b
	}
q:
	q = e + l1
	bp = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bp
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aV
	D = int64(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	aW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	aY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	Fn9870(m, b+688, b+336, b+320, b+304)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if ab == 0 {
		goto r
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a2
	Fn9166(m, b+2848, b+288, 137896, b+272, 5566704, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = e
	goto b
o:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	Fn9072(m, b+656, b+240)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto p
r:
	Fn10017(m, 42, 96824)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = r + l1
	br = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = br
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a6
	F = int64(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = F
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	Fn9881(m, b+688, b+128, b+112)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if ah == 0 {
		goto j
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	Fn9166(m, b+2848, b+96, 137896, b+80, 5566848, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = r
	goto b
}
func Fn3059(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var x, a, y, z, A, B, i, d, C, D, E, F, G, H, I, J int32
	var K, L, k, N, O, P, Q, R, S, T, U, V, W, l, j, X int32
	var Y, g, Z, aa, n, ab, ac, ad, ae, af, ag, ah int32
	var c, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, o, e, ay, az, aA, aB, aC, p, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var q, r, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, s, bk, bl, bm, bn, t, f, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, h, u, v, w, bC, bD float64
	x = m.G0
	a = x - 3008
	m.G0 = a
	if 33030144 <= uint32(a+960) {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(y-(a+960)) < 131073 {
		goto c
	}
	Fn8678(m, a+960)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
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
	ai = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aj
	Fn10157(m, a+944, a+640, 139696, 5285256)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = al
	B = 0
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	d = i + l1
	C = Fn10129(m, a+624, 106168, 14)
	b = m.M
	if C == B {
		goto d
	}
	am = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = am
	bz = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = bz
	an = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ao
	Fn10157(m, a+896, a+608, 130592, 5286192)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(d)))
	ap = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = as
	Fn3058(m, a+928, E, a+592, a+576)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	at = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = at
	bA = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = bA
	au = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = au
	av = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = av
	Fn10157(m, a+720, a+560, 594416, 5286264)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ax
	H = *(*int32)(unsafe.Add(b, _consts[11]))
	I = Fn10113(m, H+7899, l1)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = base.F64_convert_i32_u(I)
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = o
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = e
	J = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = o
	ay = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aC
	Fn510(m, a+880, a+544, J, a+528, a+512, a+496, a+480)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(d)))
	k = i + L
	bB = *(*float64)(unsafe.Add(b, uint32(k)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = bB
	p = int64(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = p
	aD = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aD
	Fn10157(m, a+720, a+464, 186784, 5286336)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aJ
	Fn10157(m, a+832, a+448, 130592, 5286408)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aL
	Fn10157(m, a+816, a+432, 139696, 5286480)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aN
	Q = Fn10129(m, a+416, 130528, 8)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = base.F64_convert_i32_s(Q)
	aO = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aP
	Fn10157(m, a+784, a+400, 97528, 5286552)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aR
	S = Fn10129(m, a+384, 102208, 10)
	b = m.M
	if S == 0 {
		h = float64(0)
		goto e
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aT
	Fn10157(m, a+768, a+368, 97528, 5286624)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aV
	U = Fn10129(m, a+352, 102208, 10)
	b = m.M
	h = base.F64_convert_i32_s(U)
e:
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = h
	u = float64(0)
	if base.F64_gt(h, u)|base.F64_lt(h, u) != 1 {
		goto f
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aX
	Fn10157(m, a+752, a+336, 368, 5286696)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aZ
	Fn10157(m, a+736, a+320, 368, 5286768)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(a)+752))
	q = *(*int64)(unsafe.Add(b, uint32(a)+744))
	w = *(*float64)(unsafe.Add(b, uint32(a)+736))
	r = *(*int64)(unsafe.Add(b, uint32(a)+760))
	if r != 1 {
		goto g
	}
	g = base.B2i32(q == 1) & base.F64_eq(v, w)
b:
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_s(g)
f:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bj
	Fn9924(m, l0, a+240, a+224, a+208, a+192, a+176, a+160)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
h:
	m.G0 = a + 3008
	return
a:
	return
d:
	aa = *(*int32)(unsafe.Add(b, uint32(d)))
	n = i + aa
	bC = *(*float64)(unsafe.Add(b, uint32(n)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = bC
	s = int64(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = s
	bk = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bk
	Fn10157(m, a+896, a+144, 188328, 5286840)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	bl = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bl
	bD = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = bD
	bm = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bn
	Fn10157(m, a+816, a+128, 594416, 5286912)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(b, _consts[11]))
	ae = Fn10113(m, ad+7899, l1)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = base.F64_convert_i32_u(ae)
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = t
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = f
	af = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = t
	bo = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bs
	Fn510(m, a+800, a+112, af, a+96, a+80, a+64, a+48)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a))) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = by
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto h
g:
	l = base.I32_wrap_i64(q)
	j = base.I32_wrap_i64(r)
	if j&-129 != 67 {
		goto i
	}
	if l&-129 == 67 {
		a0 = *(*int64)(unsafe.Add(b, uint32(a)+760))
		*(*int64)(unsafe.Add(b, uint32(a)+280)) = a0
		a1 = *(*int64)(unsafe.Add(b, uint32(a)+752))
		*(*int64)(unsafe.Add(b, uint32(a)+272)) = a1
		a2 = *(*int64)(unsafe.Add(b, uint32(a)+736))
		*(*int64)(unsafe.Add(b, uint32(a)+256)) = a2
		a3 = *(*int64)(unsafe.Add(b, uint32(a)+744))
		*(*int64)(unsafe.Add(b, uint32(a)+264)) = a3
		X = Fn10130(m, a+272, a+256)
		b = m.M
		g = X
		goto b
	}
i:
	if j != l {
		g = 0
		goto b
	}
	if j == 4 {
		a4 = *(*int64)(unsafe.Add(b, uint32(a)+760))
		*(*int64)(unsafe.Add(b, uint32(a)+312)) = a4
		a5 = *(*int64)(unsafe.Add(b, uint32(a)+752))
		*(*int64)(unsafe.Add(b, uint32(a)+304)) = a5
		a6 = *(*int64)(unsafe.Add(b, uint32(a)+736))
		*(*int64)(unsafe.Add(b, uint32(a)+288)) = a6
		a7 = *(*int64)(unsafe.Add(b, uint32(a)+744))
		*(*int64)(unsafe.Add(b, uint32(a)+296)) = a7
		Y = Fn10146(m, a+304, a+288)
		b = m.M
		g = base.B2i32(Y == 0)
		goto b
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(v) == base.I32_trunc_sat_f64_u(w))
	goto b
}
func Fn3164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var af, b, ag, ah, ai, A, p, c, aj, B, ak, al, e, am, an, ao int32
	var ap, aq, ar, as, at int32
	var j, C, D, q, au, av, aw, ax, r, ay, az, E, aA, aB, aC, F int64
	var aD, k, G, H, aE, s, aF, l, I, J, K, aG, t, L, N, O int64
	var aH, u, P, Q, R, aI, v, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var w, aS, n, S, T, U, aT, x, V, W, X, aU, y, Y, Z, aa int64
	var aV, z, aW, aX, aY, aZ, a0, a1, a2, a3, a4, ab, ac, o, ad, ae int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var f, bh, bi, bj, bk, d, bl, g, bm, h, i, bn float64
	af = m.G0
	b = af - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ag-(b+592)) < 131073 {
		goto h
	}
	Fn8678(m, b+592)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(C) != 0 {
		q = C
		goto o
	}
	D = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	q = D
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if ai != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
p:
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ax
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = 4
	Fn9120(m, b+544, A)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+544))
	c = p + base.I32_trunc_sat_f64_u(bh)
	bi = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bi
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = f
	aj = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682299953698045952
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(r)
	ay = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ay)
	bj = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bj
	az = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(az)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	if B != 0 {
		goto q
	}
	ak = Fn10115(m, 194712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(ak)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	aA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	Fn9394(m, b+496, b+304, 2180616, b+288)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
r:
	e = p + l1
	bk = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bk
	F = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	aD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	k = *(*int64)(unsafe.Add(a, uint32(b)+552))
	d = *(*float64)(unsafe.Add(a, uint32(b)+544))
	Fn10157(m, b+560, b+272, 110064, 2827824)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = H
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aE
	bl = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	Fn10157(m, b+496, b+256, 171528, 2827896)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	aF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	g = *(*float64)(unsafe.Add(a, uint32(b)+560))
	I = s + -1
	if 3 < uint64(I) {
		goto b
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto s
	}
	J = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(J) {
		goto t
	}
	K = J
u:
	t = K
i:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	L = k + -1
	if 3 < uint64(L) {
		goto c
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto v
	}
	N = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(N) {
		goto w
	}
	O = N
x:
	u = O
j:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674183160
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = u
	P = r + -1
	if 3 < uint64(P) {
		goto d
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto y
	}
	Q = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(Q) {
		goto z
	}
	R = Q
A:
	v = R
k:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = v
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	Fn9895(m, b+496, b+240, b+224, b+208, 5, b+424)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aP
	bm = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bm
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	Fn10157(m, b+496, b+192, 127912, 2827968)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aS
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+560))
	S = w + -1
	if 3 < uint64(S) {
		goto e
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto B
	}
	T = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(T) {
		goto C
	}
	U = T
D:
	x = U
l:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	V = k + -1
	if 3 < uint64(V) {
		goto f
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto E
	}
	W = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(W) {
		goto F
	}
	X = W
G:
	y = X
m:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	Y = q + -1
	if 3 < uint64(Y) {
		goto g
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto H
	}
	Z = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(Z) {
		goto I
	}
	aa = Z
J:
	z = aa
n:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	aW = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	Fn9895(m, b+496, b+176, b+160, b+144, 5, b+352)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a2
	bn = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bn
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	Fn10157(m, b+496, b+128, 171584, 2828040)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ac
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	ae = 4685135594186080256
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	a9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	Fn9924(m, b+496, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if at == 0 {
		goto K
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn10004(m, l0, b+16, b)
	a = m.M
L:
	m.G0 = b + 2640
	return
a:
	return
q:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(B)
	goto r
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
s:
	if base.F64_ge(g, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
M:
	aG = Fn9997(m, g)
	a = m.M
	t = aG
	goto i
t:
	K = 9221120237041090560
	goto u
c:
	u = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
v:
	if base.F64_ge(d, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
N:
	aH = Fn9997(m, d)
	a = m.M
	u = aH
	goto j
w:
	O = 9221120237041090560
	goto x
d:
	v = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
y:
	if base.F64_ge(f, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
O:
	aI = Fn9997(m, f)
	a = m.M
	v = aI
	goto k
z:
	R = 9221120237041090560
	goto A
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
B:
	if base.F64_ge(h, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
P:
	aT = Fn9997(m, h)
	a = m.M
	x = aT
	goto l
C:
	U = 9221120237041090560
	goto D
f:
	y = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto m
E:
	if base.F64_ge(d, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto f
	}
Q:
	aU = Fn9997(m, d)
	a = m.M
	y = aU
	goto m
F:
	X = 9221120237041090560
	goto G
g:
	z = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
H:
	if base.F64_ge(i, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
R:
	aV = Fn9997(m, i)
	a = m.M
	z = aV
	goto n
I:
	aa = 9221120237041090560
	goto J
K:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto L
}
func Fn4091(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var V, a, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq int32
	var c, e, f, ar, as, g, at, au, h, i, j, k, av, aw, ax, ay int64
	var az, aA, aB, aC, l, n, aD, aE, aF, aG, aH, aI, o, p, q, r int64
	var aJ, aK, aL, aM, s, aN, aO, t, u, v, aP, aQ, aR, w, aS, aT int64
	var aU, aV, x, y, z, A, aW, aX, aY, aZ, a0, a1, a2, a3, B, C int64
	var a4, a5, a6, a7, a8, a9, D, E, ba, bb, bc, bd, be, bf, bg, bh int64
	var F, bi, bj, G, d, H, I, J, K, bk, bl, L int64
	var N, O, P, Q, R, S, T, U float64
	V = m.G0
	a = V - 3040
	m.G0 = a
	if 33030144 <= uint32(a+992) {
		goto c
	}
	W = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(W-(a+992)) < 131073 {
		goto c
	}
	Fn8678(m, a+992)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = e
	f = 4681370866372575232
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = f
	Fn9239(m, a+976, a+608, -498112278)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(a)+984))
	if Z != 6 {
		goto j
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = as
	Fn8778(m, a+848, a+512)
	b = m.M
	g = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if 1 < uint64(g+-1) {
		goto k
	}
	N = *(*float64)(unsafe.Add(b, uint32(a)+848))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto d
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = p
	q = 4692513179769503744
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = o
	aJ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	aK = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aJ
	Fn9870(m, a+944, a+400, a+384, a+368)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
l:
	aL = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aM
m:
	s = *(*int64)(unsafe.Add(b, uint32(a)+968))
	if 1 < uint64(s+-1) {
		goto n
	}
	P = *(*float64)(unsafe.Add(b, uint32(a)+960))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto f
	}
b:
	L = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(b, uint32(l0))) = L
	m.G0 = a + 3040
	return
a:
	return
j:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aC
	Fn10157(m, a+896, a+592, 96720, 6248472)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = l
	n = 4692513179769503744
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = n
	aD = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	aI = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aH
	Fn9876(m, a+960, a+576, a+560, a+544, a+528)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto m
d:
	h = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = h
	Fn10157(m, a+912, a+480, 96720, 4394544)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = j
	k = 4692513179769503744
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = k
	av = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	aA = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = az
	Fn9876(m, a+944, a+464, a+448, a+432, a+416)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto l
k:
	if g == 0 {
		goto e
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = au
	aa = Fn10003(m, a+496)
	b = m.M
	if aa == 0 {
		goto e
	}
	goto d
f:
	t = 4681370866372575232
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = u
	Fn9239(m, a+784, a+336, -498112278)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = v
	aP = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aP
	if base.I32_wrap_i64(v) != 6 {
		goto o
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aR
	Fn8778(m, a+752, a+240)
	b = m.M
	w = *(*int64)(unsafe.Add(b, uint32(a)+760))
	if 1 < uint64(w+-1) {
		goto p
	}
	R = *(*float64)(unsafe.Add(b, uint32(a)+752))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto g
	}
h:
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = D
	E = 4691525406010900480
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = E
	ba = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	bd = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bc
	Fn9870(m, a+784, a+128, a+112, a+96)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bf
q:
	bg = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bh
r:
	F = *(*int64)(unsafe.Add(b, uint32(a)+936))
	if 1 < uint64(F+-1) {
		goto s
	}
	T = *(*float64)(unsafe.Add(b, uint32(a)+928))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) != 1 {
		goto b
	}
i:
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = G
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = d
	H = 7
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = H
	I = 4692513454647410688
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = d
	K = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	Fn9118(m, a+688, a+64, a+48, a+32, a+16)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a))) = bl
	Fn10015(m, a)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if s == 0 {
		goto b
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aO
	ag = Fn10003(m, a+352)
	b = m.M
	if ag == 0 {
		goto b
	}
	goto f
o:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a3
	Fn10157(m, a+880, a+320, 96720, 6248544)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = B
	C = 4691525406010900480
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = C
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	a9 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = a8
	Fn9876(m, a+928, a+304, a+288, a+272, a+256)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto r
g:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aV
	Fn10157(m, a+784, a+208, 96720, 4394616)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = z
	A = 4691525406010900480
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = x
	aW = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	aZ = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aY
	Fn9876(m, a+784, a+192, a+176, a+160, a+144)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = a1
	goto q
p:
	if w == 0 {
		goto h
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aT
	ai = Fn10003(m, a+224)
	b = m.M
	if ai == 0 {
		goto h
	}
	goto g
s:
	if F == 0 {
		goto b
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bj
	ao = Fn10003(m, a+80)
	b = m.M
	if ao == 0 {
		goto b
	}
	goto i
	goto i
}
func Fn4587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, U, V, f, n, d, g, W, o, X, Y, Z, aa, ab, ac int32
	var ad, ae, e, p, q, af, r, s, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, k, l, aB int32
	var h, aC, t, aD, aE, aF, aG int32
	var c, aH, aI, u, aJ, aK, aL, v, w, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, x, i, aU, y, z, j, aV, A, B, C, D, aW, E, aX, aY int64
	var aZ, F, a0, a1, G, H, I, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, J, bd, be, bf, bg, bh, bi, bj, K, bk, L, bl, bm, bn int64
	var bo, bp, bq, N, br, bs, bt, bu, bv, bw, O, P int64
	var bx, by, bz, bA, bB, Q, R, S, bC, bD, bE, bF float64
	T = m.G0
	b = T - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(U-(b+800)) < 131073 {
		goto b
	}
	Fn8678(m, b+800)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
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
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	f = Fn10114(m, l1, 3)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aI
	n = 2
	Fn9120(m, b+768, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = *(*float64)(unsafe.Add(a, uint32(b)+768))
	g = d + base.I32_trunc_sat_f64_u(bx)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	W = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(W)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if o != 0 {
		goto f
	}
	X = Fn10115(m, 207344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(X)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aL
	Fn9394(m, b+624, b+496, 2184720, b+480)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	w = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = w
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	aO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aP
	Fn9304(m, b+624, b+464, b+448, b+432)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	ac = Fn10113(m, ab+1093, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad == aa {
		goto h
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aT
	Fn9166(m, b+784, b+416, 6328, b+400, 2903928, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	e = d + f
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(p)
	q = d + p
	x = int64(*(*uint8)(unsafe.Add(a, uint32(q)+208)))
	by = *(*float64)(unsafe.Add(a, uint32(q)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = x
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	aU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aU
	Fn9881(m, b+624, b+384, b+368)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+624))
	y = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bz
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto i
	}
	Fn10056(m, f)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(r)
	s = d + r
	z = int64(*(*uint8)(unsafe.Add(a, uint32(s)+160)))
	bA = *(*float64)(unsafe.Add(a, uint32(s)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = z
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	aV = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aV
	Fn9881(m, b+624, b+352, b+336)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+624))
	A = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bB
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto j
	}
	Fn10056(m, f)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, _consts[46]))
	if ah != 0 {
		Q = float64(87792)
		goto k
	}
	ai = Fn9354(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Q = base.F64_convert_i32_u(ai)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = Q
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = B
	C = 4681382961000480768
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = D
	aW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	Fn9303(m, b+624, b+320, b+304, 1865583036)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = E
	aX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aX
	if base.I32_wrap_i64(E) != 6 {
		goto l
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	Fn8778(m, b+544, b+208)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(F+-1) {
		goto m
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+544))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto c
	}
d:
	ax = Fn9364(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(ax)
	K = 7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	bk = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	Fn10157(m, b+720, b+96, 96544, 2185800)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	k = Fn10049(m, aA, 72)
	a = m.M
	l = d + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(k)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	bl = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	Fn9302(m, b+624, b+80, b+64, b+48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+624))
	Fn9120(m, b+736, 2)
	a = m.M
	bD = *(*float64)(unsafe.Add(a, uint32(b)+736))
	h = d + base.I32_trunc_sat_f64_u(bD)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bq)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = bC
	aC = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aC)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	if t != 0 {
		goto n
	}
	aD = Fn10115(m, 207496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aD)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	br = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	Fn9394(m, b+624, b+32, 2185872, b+16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
o:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if bu != 7 {
		goto p
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(bE) == 0 {
		goto q
	}
p:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	Fn10157(m, b+624, b, 207480, 2185944)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+624))
	O = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bF
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto r
	}
	Fn10056(m, f)
	a = m.M
r:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 2848
	return
a:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(o)
	goto g
h:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ba
	Fn10157(m, b+704, b+288, 207472, 6192744)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bc
	as = Fn9364(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(as)
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	bd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bd
	Fn10157(m, b+656, b+272, 96544, 2904072)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	Fn9870(m, b+624, b+256, b+240, b+224)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto e
c:
	G = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	Fn10157(m, b+720, b+176, 207472, 2904000)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn9364(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(an)
	I = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	Fn10157(m, b+688, b+160, 96544, 2185728)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	Fn9870(m, b+624, b+144, b+128, b+112)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
m:
	if F == 0 {
		goto d
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a1
	al = Fn10003(m, b+192)
	a = m.M
	if al == 0 {
		goto d
	}
	goto c
n:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(t)
	goto o
q:
	Fn10017(m, 42, 96968)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aa, b, ab, ac, ad, ae, u, d, f, af, g, p, ag, v, w, x int32
	var ah, ai, aj, ak, y, h, al, i, q, am, z, A, B, an, C, ao int32
	var ap, aq, ar, D, E, e, j, as, k, r, at, F, G, H, au, av int32
	var aw, ax, ay, az, l, n, I, J, aA, aB, aC, aD int32
	var c, aE, aF, K, aG, aH, aI, aJ, aK, aL, L, N, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, O, aU, aV, aW, aX, aY, aZ, P, Q, R, a0, a1 int64
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, o, bf, bg int64
	var bh, bi, bj, s, t, bk, bl, bm, bn, S, T, bo, bp, bq, br, bs int64
	var bt, bu, bv, U, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, V int64
	var W, X, bH, bI, Y, Z, bJ, bK, bL, bM, bN, bO float64
	aa = m.G0
	b = aa - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ab-(b+704)) < 131073 {
		goto e
	}
	Fn8678(m, b+704)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aF
	Fn10157(m, b+688, b+480, 130528, 3440976)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(K+-1) {
		goto k
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+688))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto c
	}
b:
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = be
	Fn10157(m, b+528, b+240, 127048, 3441408)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = o
	bf = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bf
	if o == 0 {
		goto f
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+688))
	D = base.I32_trunc_sat_f64_u(bM)
	if o != 7 {
		goto l
	}
	if D == 0 {
		goto f
	}
l:
	E = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = *(*float64)(unsafe.Add(a, uint32(l2)))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bg == 7 {
		goto m
	}
	j = E
n:
	if j == 0 {
		k = E
		goto o
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(e+j)+6)))
	k = as
o:
	if k == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+k<<2&28)+uint32(_consts[48])))
	if int32(uint32(r)>>16) != k {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+j)+12))
	F = e + at
	G = r & 65535
	H = G << 3
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bh
	bO = *(*float64)(unsafe.Add(a, uint32(F+H+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bO
p:
	s = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	Fn9870(m, b+624, b+208, b+192, b+176)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if base.I32_wrap_i64(o) != 72 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+D)+12))
	if aw == 0 {
		goto r
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	Fn10157(m, b+560, b+96, 111680, 3441552)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	Fn9870(m, b+592, b+80, b+64, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
d:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = b + 2752
	return
a:
	return
c:
	u = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = *(*float64)(unsafe.Add(a, uint32(l2)))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aI == 7 {
		goto s
	}
	f = u
t:
	if f == 0 {
		g = u
		goto u
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = af
u:
	if g == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[49])))
	if int32(uint32(p)>>16) != g {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	v = d + ag
	w = p & 65535
	x = w << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aJ
	bI = *(*float64)(unsafe.Add(a, uint32(v+x+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bI
v:
	L = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = L
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aN
	Fn10157(m, b+640, b+432, 130592, 3441120)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	Fn9870(m, b+512, b+416, b+400, b+384)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(O+-1) {
		goto w
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+512))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto i
	}
	goto b
k:
	if K == 0 {
		goto c
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aH
	ae = Fn10003(m, b+464)
	a = m.M
	if ae != 0 {
		goto b
	}
	goto c
s:
	f = base.I32_trunc_sat_f64_u(bH)
	goto t
h:
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aL
	Fn9162(m, b+528, b+448, 245048, 3441048)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto v
i:
	y = 0
	bJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aW == 7 {
		goto x
	}
	h = y
y:
	if h == 0 {
		i = y
		goto z
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = al
z:
	if i == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[50])))
	if int32(uint32(q)>>16) != i {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	z = d + am
	A = q & 65535
	B = A << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aX
	bK = *(*float64)(unsafe.Add(a, uint32(z+B+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bK
A:
	P = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(l1)
	C = d + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(C)+144)))
	bL = *(*float64)(unsafe.Add(a, uint32(C)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = R
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	Fn10157(m, b+608, b+336, 234216, 3441264)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	Fn10157(m, b+576, b+320, 130592, 3441336)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a7
	Fn9876(m, b+528, b+304, b+288, b+272, b+256)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
w:
	if O == 0 {
		goto b
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aV
	ak = Fn10003(m, b+368)
	a = m.M
	if ak == 0 {
		goto b
	}
	goto i
x:
	h = base.I32_trunc_sat_f64_u(bJ)
	goto y
j:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aZ
	Fn9162(m, b+528, b+352, 245448, 3441192)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto A
f:
	Fn10017(m, 42, 97192)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	j = base.I32_trunc_sat_f64_u(bN)
	goto n
g:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	Fn9162(m, b+528, b+224, 245072, 3441480)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto p
q:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bA
	Fn10157(m, b+544, b+160, 111680, 6205848)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	Fn9870(m, b+528, b+144, b+128, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
r:
	az = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	l = Fn10049(m, az, 72)
	a = m.M
	n = e + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	I = 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + I
	J = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	bu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	Fn10109(m, l, J, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	bw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	Fn9301(m, b+592, b+I, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var W, b, X, Y, Z, aa, ab, e, h, ac, c, q, ad, ae, af, ag int32
	var ah, i, r, s, l, ai, aj, ak, t, al, u, n, am, an, ao, ap int32
	var aq, v, j, f, ar, k, o, as, w, x, y, at, au, av, aw, ax int32
	var d, z, ay, az, A, aA, aB, aC, aD, aE, aF, aG, B, C, D, aH int64
	var aI, E, aJ, aK, aL, aM, F, aN, aO, G, H, I, aP, p, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, J, K, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, a9, L, N, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var O, P, g, bt, Q, R, bu, S, T, U, V, bv float64
	W = m.G0
	b = W - 2624
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+544)) < 131073 {
		goto f
	}
	Fn8678(m, b+544)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(z+-1) {
		goto o
	}
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 739736)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
g:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	Fn8752(m, b+528, b+344)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aC&4294967167 != 67 {
		goto p
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aE
q:
	B = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4694600808753266688
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 0
	Fn10143(m, b+2608, 3, b+432)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aI
	E = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	g = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	e = b + 416
	h = b + 312
	ac = m.G0
	c = ac - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if q == 6 {
		goto r
	}
	if q != 33 {
		goto s
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aK
	Fn8721(m, c+32, c+16)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aM
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	F = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(F+-1) {
		goto t
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+416))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if z == 0 {
		goto h
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	Z = Fn10003(m, b+360)
	a = m.M
	if Z == 0 {
		goto h
	}
	goto g
p:
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aG
	Fn9072(m, b+2608, b+328)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	bt = *(*float64)(unsafe.Add(a, uint32(h)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+base.I32_trunc_sat_f64_u(bt))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[51]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(af)>>4) & 1)
	goto i
s:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	G = E + -1
	if 3 < uint64(G) {
		goto e
	}
	switch base.I32_wrap_i64(G) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto u
	}
	H = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(H) {
		goto v
	}
	I = H
w:
	p = I
l:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	aR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	Fn9895(m, b+496, b+280, b+264, b+248, 1, b+408)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	i = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if i < 6 {
		goto a
	}
	if i&2147483519 == 67 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+496))
	r = 0
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bu) != r) == r {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	S = *(*float64)(unsafe.Add(a, uint32(l3)))
	T = *(*float64)(unsafe.Add(a, uint32(b)+496))
	K = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if K != 1 {
		goto x
	}
	if J != 1 {
		goto c
	}
	if base.F64_ne(T, S) != 0 {
		goto c
	}
a:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aq == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 4694601289789603840
	v = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*float64)(unsafe.Add(a, uint32(b)+496))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if bo == 7 {
		goto z
	}
	f = v
A:
	if f == 0 {
		k = v
		goto B
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(j+f)+6)))
	k = ar
B:
	if k == 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(j+k<<2&28)+uint32(_consts[52])))
	if int32(uint32(o)>>16) != k {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(j+f)+12))
	w = j + as
	x = o & 65535
	y = x << 3
	*(*int64)(unsafe.Add(a, uint32(w+y+o&65528)+8)) = 4694601289789603840
	at = 195
	*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))) = uint8(at)
	Fn10056(m, f)
	a = m.M
n:
	m.G0 = b + 2624
	return
t:
	if F == 0 {
		goto k
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	ag = Fn10003(m, b+296)
	a = m.M
	if ag == 0 {
		goto k
	}
	goto j
e:
	p = E<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto l
u:
	if base.F64_ge(g, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
C:
	aP = Fn9997(m, g)
	a = m.M
	p = aP
	goto l
v:
	I = 9221120237041090560
	goto w
c:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a7
	Fn10157(m, b+480, b+168, 376, 5509320)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	t = i + -6
	if 27 < uint32(t) {
		goto d
	}
	if int32(1)<<(uint(t)%32)&134217731 == 0 {
		goto d
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a9
	Fn8763(m, b+392, b+152)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+392))
	L = *(*int64)(unsafe.Add(a, uint32(b)+488))
	V = *(*float64)(unsafe.Add(a, uint32(b)+480))
	N = *(*int64)(unsafe.Add(a, uint32(b)+400))
	if N != 1 {
		goto D
	}
	if L != 1 {
		goto a
	}
	if base.F64_eq(U, V) != 0 {
		goto d
	}
	goto a
x:
	s = base.I32_wrap_i64(J)
	l = base.I32_wrap_i64(K)
	if l&-129 != 67 {
		goto E
	}
	if s&-129 == 67 {
		goto F
	}
E:
	if l != s {
		goto c
	}
	if l != 4 {
		goto G
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a1
	ai = Fn10146(m, b+232, b+216)
	a = m.M
	if ai != 0 {
		goto c
	}
	goto a
F:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	aj = Fn10130(m, b+200, b+184)
	a = m.M
	if aj != 0 {
		goto a
	}
	goto c
G:
	if base.I32_trunc_sat_f64_u(T) != base.I32_trunc_sat_f64_u(S) {
		goto c
	}
	goto a
d:
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	Fn8763(m, b+376, b+72)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	Fn9299(m, b+2608, b+56, b+40)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto a
D:
	u = base.I32_wrap_i64(L)
	n = base.I32_wrap_i64(N)
	if n&-129 != 67 {
		goto H
	}
	if u&-129 == 67 {
		goto I
	}
H:
	if n != u {
		goto a
	}
	if n != 4 {
		goto J
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	am = Fn10146(m, b+136, b+120)
	a = m.M
	if am == 0 {
		goto d
	}
	goto a
I:
	be = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	an = Fn10130(m, b+104, b+88)
	a = m.M
	if an == 0 {
		goto a
	}
	goto d
J:
	if base.I32_trunc_sat_f64_u(U) == base.I32_trunc_sat_f64_u(V) {
		goto d
	}
	goto a
y:
	Fn10017(m, 43, 262008)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	f = base.I32_trunc_sat_f64_u(bv)
	goto A
m:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	Fn9166(m, b+2608, b+24, 368, b+8, 5509392, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto n
	goto n
}
func Fn5521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var T, b, U, V, d, j, W, g, X, Y, Z, aa, ab, n, ac, ad int32
	var ae, af, k, ag, o, f, p, q, ah, ai, r, e, aj, ak, s, al int32
	var am, an, ao, h, ap, aq, ar, as, at, au int32
	var c, t, u, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, v int64
	var aH, aI, w, aJ, aK, x, y, z, aL, aM, aN, aO, aP, A, B, C int64
	var D, aQ, aR, aS, E, aT, aU, aV, aW, aX, aY, F, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, G, H, i, ba, bb, bc, bd, l, be int64
	var bf, bg, I, J, bh, bi, K, L, N, O, bj, bk, P, Q, bl, bm int64
	var bn, bo, R int64
	var bp, bq, br, bs, bt, S, bu, bv, bw, bx, by, bz, bA float64
	T = m.G0
	b = T - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(U-(b+880)) < 131073 {
		goto b
	}
	Fn8678(m, b+880)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	j = d + l1
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	g = d + W
	t = int64(*(*uint8)(unsafe.Add(a, uint32(g)+256)))
	bp = *(*float64)(unsafe.Add(a, uint32(g)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = t
	u = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[53]))))
	bq = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	av = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	ay = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aw
	Fn9876(m, b+800, b+528, b+512, b+496, b+480)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aA
	Fn10157(m, b+784, b+464, 183536, 6061776)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aC
	Fn10157(m, b+768, b+448, 111736, 6061848)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	Fn9900(m, b+864, b+432, b+416)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	n = d + ab
	br = *(*float64)(unsafe.Add(a, uint32(n)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = br
	v = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	aH = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	Fn10157(m, b+672, b+400, 487464, 6061920)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aI
	bs = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bs
	w = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if base.B2i32(w == 0) == 0 {
		goto d
	}
	S = float64(0)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(l1)
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aK
	Fn10157(m, b+672, b+384, 183536, 6061992)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	Fn5512(m, b+672, b, b+368)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aL
	if z&4294967167 != 67 {
		goto f
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aN
g:
	A = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = C
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = D
	Fn10143(m, b+736, 3, b+624)
	a = m.M
	k = Fn10106(m, 0, 2)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aR
	Fn10157(m, b+672, b+336, 128032, 6062064)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+680))
	o = 3
	Fn9120(m, b+720, o)
	a = m.M
	bv = *(*float64)(unsafe.Add(a, uint32(b)+720))
	f = d + base.I32_trunc_sat_f64_u(bv)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aS)
	p = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bu
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4695880296690614272
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(o)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	if q != 0 {
		goto h
	}
	ah = Fn10115(m, 888664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(ah)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	aT = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	Fn9394(m, b+672, b+320, 2602536, b+304)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
i:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	Fn10112(m, k, 0, b+288)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+k))) = 1
	r = 4
	Fn9120(m, b+704, r)
	a = m.M
	bw = *(*float64)(unsafe.Add(a, uint32(b)+704))
	e = d + base.I32_trunc_sat_f64_u(bw)
	aj = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4695879540776370176
	bx = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bx
	aY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aY)
	ak = 1864
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(ak)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(k)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	if s != 0 {
		goto j
	}
	al = Fn10115(m, 888704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(al)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	Fn9394(m, b+672, b+272, 2602608, b+256)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
k:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	Fn9876(m, b+672, b+240, b+224, b+208, b+192)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	h = d + ao
	by = *(*float64)(unsafe.Add(a, uint32(h)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = by
	G = int64(*(*uint8)(unsafe.Add(a, uint32(h)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = G
	H = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = H
	bz = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	ba = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	bd = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	Fn9876(m, b+672, b+176, b+160, b+144, b+128)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = l
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = be
	if l == 0 {
		goto l
	}
	if l != 7 {
		goto c
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.I32_trunc_sat_f64_u(bA) != 0 {
		goto c
	}
l:
	Fn10017(m, 42, 97192)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	bt = *(*float64)(unsafe.Add(a, uint32(b)+864))
	S = base.F64_convert_i32_u(base.B2i32(w != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bt) != 0))
	goto e
f:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aP
	Fn9072(m, b+672, b+352)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(q)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(s)
	goto k
c:
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	Fn10157(m, b+672, b+112, 183536, 6062136)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn10157(m, b+672, b+96, 111736, 6062208)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bi
	K = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = K
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = L
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = N
	O = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	bj = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	Fn8869(m, b+672, b+80, b+64, b+48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Q
	bl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn9901(m, b+672, b+32, b+16, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 2928
	return
}
func Fn5741(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, b, aj, ak, e, n, i, al, am, an, ao, ap, y, q, d, z int32
	var aq, ar, A, as, r, at, au, av, B, aw, ax, ay, o, j, az, C int32
	var aA, aB, D, s, aC, aD, aE, E, aF, aG, aH, t, F, aI, aJ, G int32
	var H, aK, aL, aM int32
	var c, I, aN, aO, aP, aQ, J, K, aR, aS, aT, aU, f, aV, aW, aX int64
	var aY, g, L, N, aZ, a0, a1, a2, a3, O, P, Q, a4, R, a5, a6 int64
	var u, S, T, a7, a8, U, V, v, W, a9, ba, bb, bc, bd, p, h int64
	var X, Y, Z, be, bf, aa, ab, bg, bh, bi, ac, w, bj, ad, bk, bl int64
	var ae, k, x, bm, bn, bo, bp, bq, af, br, bs, bt int64
	var bu, bv, bw, ag, ah, bx, by, bz, bA, bB, bC, l, bD float64
	ai = m.G0
	b = ai - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aj-(b+560)) < 131073 {
		goto k
	}
	Fn8678(m, b+560)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
k:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	n = Fn10114(m, l1, 2)
	a = m.M
	i = e + n
	bu = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = bu
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(I)
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto o
	}
	Fn10056(m, n)
	a = m.M
o:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	Fn10157(m, b+544, b+320, 127048, 4714944)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aQ
	Fn10157(m, b+528, b+304, 622128, 4715016)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	bv = *(*float64)(unsafe.Add(a, uint32(b)+528))
	K = int64(*(*uint32)(unsafe.Add(a, uint32(b)+536)))
	if K == 72 {
		goto p
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
	Fn9115(m, b+512, b+288)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aU
	Fn10116(m, b+272)
	a = m.M
p:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[11]))
	y = base.I32_trunc_sat_f64_u(bv)
	q = e + y
	d = ao
q:
	if K != 72 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if z <= d {
		goto c
	}
	if uint32(z) <= uint32(d) {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aq) <= uint32(d) {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = *(*int64)(unsafe.Add(a, uint32(e+ar+d<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a4
	if base.I32_wrap_i64(Q) != 0 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(y)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	Fn9424(m, b+480, b+208, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
t:
	o = d + 1
f:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a6
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = u
	S = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = S
	j = base.I32_wrap_i64(S)
	if uint32(j+-80) < 12 {
		X = u
		goto l
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+496))
	T = 0
	if j == 72 {
		p = T
		goto g
	}
	if j == 195 {
		p = T
		goto g
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	Fn9115(m, b+416, b+192)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	Fn10116(m, b+176)
	a = m.M
	bz = *(*float64)(unsafe.Add(a, uint32(b)+480))
	C = base.I32_trunc_sat_f64_u(bz)
	v = *(*int64)(unsafe.Add(a, uint32(b)+488))
	W = v & 4294967295
	if W != 0 {
		goto u
	}
	if C == 0 {
		p = v
		goto g
	}
u:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	Fn8912(m, b+416, b+144)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	Fn9207(m, b+416, b+128)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+424))
	bA = *(*float64)(unsafe.Add(a, uint32(b)+416))
	t = base.B2i32(W == 0) | base.B2i32(C != 0)
	k = bd
	l = bA
	x = v
m:
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = l
	F = base.I32_wrap_i64(k)
	if uint32(F) < 3 {
		goto v
	}
	Fn10056(m, n)
	a = m.M
v:
	if (base.B2i32(x != 0)|t)&1 == 0 {
		goto w
	}
	Fn10117(m)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	Fn9116(m, b+416, b+48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
w:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	Fn10157(m, b+416, b+32, 622144, 4720992)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bq
	bD = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bD
	G = Fn10114(m, n, 1)
	a = m.M
	H = e + G
	*(*uint8)(unsafe.Add(a, uint32(H)+16)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(H)+8)) = l
	aK = Fn10113(m, ap+7382, G)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(aK)
	af = 6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = af
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	br = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	Fn106(m, b+416, aL, b+16, b)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		d = o
		goto q
	}
a:
	return
d:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = P
	goto e
c:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if a1 != 0 {
		goto x
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(bx) == 0 {
		goto y
	}
x:
	Fn10117(m)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	Fn9116(m, b+416, b+224)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
y:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 2608
	return
r:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aW
	Fn9207(m, b+416, b+256)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	bw = *(*float64)(unsafe.Add(a, uint32(b)+512))
	r = e + base.I32_trunc_sat_f64_u(bw)
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(at) < 3 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(au) <= 2 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+av)+16))
	if g == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(g) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
i:
	N = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(N+-1) {
		goto A
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		o = d
		goto f
	}
	goto c
s:
	if f&4398046511104 != 0 {
		A = b + 416
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
h:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = L
	goto i
z:
	if g&4398046511104 != 0 {
		B = b + 384
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto i
A:
	if N == 0 {
		o = d
		goto f
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a0
	aw = Fn10003(m, b+240)
	a = m.M
	if aw == 0 {
		o = d
		goto f
	}
	goto c
b:
	w = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	bj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bj
	if base.I32_wrap_i64(w) != 0 {
		ae = w
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(D)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	bk = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	Fn9424(m, b+448, b+160, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+456))
	ae = bl
B:
	bC = *(*float64)(unsafe.Add(a, uint32(b)+448))
	t = 0
	k = ae
	l = bC
	x = p
	goto m
j:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac
	goto b
l:
	if j&-129 != 67 {
		goto C
	}
	Y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Z
	be = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn9060(m, b+416, b+80, b+64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
n:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+424))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+416))
	t = 0
	k = bi
	l = bB
	x = X
	goto m
g:
	if j != 72 {
		X = p
		goto l
	}
	D = base.I32_trunc_sat_f64_u(by)
	s = e + D
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aC) < 2 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(aD) <= 1 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+aE)+8))
	if h == 0 {
		goto j
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
		goto b
	}
	if h&4398046511104 != 0 {
		E = b + 416
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto b
C:
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	bg = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	Fn9878(m, b+416, b+112, b+96)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn5933(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, x, y, z, A, B, C, D, E int32
	var F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, e, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var c, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, f, aR, aS, g, h, aT, aU, i, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, j, k, d, bf, bg, bh, bi, l, bj, bk, bl, bm, bn, bo, bp int64
	var n, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, o, p float64
	q = m.G0
	b = q - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+848)) < 131073 {
		goto f
	}
	Fn8678(m, b+848)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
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
	Fn5926(m, b+832, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ay
	u = Fn10129(m, b+592, 570616, 1)
	a = m.M
	if u != 0 {
		goto h
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aA
	v = Fn10129(m, b+576, 570624, 1)
	a = m.M
	if v != 0 {
		goto i
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aC
	w = Fn10129(m, b+560, 125408, 1)
	a = m.M
	if w != 0 {
		goto j
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aE
	x = Fn10129(m, b+544, 570632, 1)
	a = m.M
	if x != 0 {
		goto k
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aG
	y = Fn10129(m, b+528, 570640, 1)
	a = m.M
	if y != 0 {
		goto l
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aI
	z = Fn10129(m, b+512, 265936, 1)
	a = m.M
	if z != 0 {
		goto m
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aK
	A = Fn10129(m, b+496, 3016, 1)
	a = m.M
	if A != 0 {
		goto n
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aM
	B = Fn10129(m, b+368, 460432, 1)
	a = m.M
	if B != 0 {
		goto o
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aO
	C = Fn10129(m, b+352, 265928, 1)
	a = m.M
	if C != 0 {
		goto p
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aQ
	D = Fn10129(m, b+336, 97272, 1)
	a = m.M
	if D != 0 {
		goto e
	}
	f = 67
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	aR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	g = 4693142306579021824
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	E = Fn10154(m, b+320, b+304)
	a = m.M
	if E != 0 {
		goto e
	}
	h = 67
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	aT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aU
	i = 4693142375298498560
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	F = Fn10154(m, b+288, b+272)
	a = m.M
	if F != 0 {
		goto e
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aW
	G = Fn10129(m, b+256, 125960, 1)
	a = m.M
	if G != 0 {
		goto q
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aY
	H = Fn10129(m, b+224, 125256, 1)
	a = m.M
	if H != 0 {
		goto c
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	I = Fn10129(m, b+208, 497600, 1)
	a = m.M
	if I != 0 {
		goto c
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a2
	J = Fn10129(m, b+192, 496600, 1)
	a = m.M
	if J != 0 {
		goto c
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a4
	K = Fn10129(m, b+176, 495256, 1)
	a = m.M
	if K != 0 {
		goto c
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	L = Fn10129(m, b+160, 493864, 1)
	a = m.M
	if L != 0 {
		goto c
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a8
	N = Fn10129(m, b+144, 493856, 1)
	a = m.M
	if N != 0 {
		goto c
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	O = Fn10129(m, b+128, 495096, 1)
	a = m.M
	if O != 0 {
		goto c
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	P = Fn10129(m, b+112, 494000, 1)
	a = m.M
	if P != 0 {
		goto c
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	Q = Fn10129(m, b+96, 468920, 1)
	a = m.M
	if Q != 0 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = k
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	R = Fn10154(m, b+48, b+32)
	a = m.M
	if R == 0 {
		goto r
	}
	Fn5927(m, b+816, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	Fn5930(m, b+608, l1, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	Fn10015(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	Fn5927(m, b+752, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bz
	Fn5930(m, b+656, l1, b+400)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bB
	Fn10015(m, b+384)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2896
	return
r:
	Fn5927(m, l0, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
c:
	Fn5927(m, b+816, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	Fn5930(m, b+624, l1, b+80)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	Fn10015(m, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn5927(m, b+688, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn5926(m, b+640, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	ao = Fn10129(m, b+240, 97272, 1)
	a = m.M
	if ao == 0 {
		goto s
	}
	Fn5927(m, b+688, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
e:
	Fn5927(m, b+688, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
p:
	Fn5927(m, b+688, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn5935(m, l0, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
o:
	Fn5927(m, b+688, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn5934(m, l0, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
n:
	Fn5927(m, b+688, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	e = ac + l1
	bC = *(*float64)(unsafe.Add(a, uint32(e)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bC
	l = int64(*(*uint8)(unsafe.Add(a, uint32(e)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	bj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bj
	Fn10157(m, b+784, b+480, 569672, 4489872)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn5926(m, b+768, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bp
	Fn9870(m, b+672, b+464, b+448, b+432)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(n+-1) {
		goto t
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+672))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto d
	}
	goto g
m:
	Fn5927(m, b+688, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683393967767683072
	goto b
l:
	Fn5927(m, b+688, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683392868256055296
	goto b
k:
	Fn5927(m, b+688, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683392318500241408
	goto b
j:
	Fn5927(m, b+688, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4681420894151639040
	goto b
i:
	Fn5927(m, b+688, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683394517523496960
	goto b
h:
	Fn5927(m, b+688, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683393418011869184
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4691424800696958976
	goto b
t:
	if n == 0 {
		goto d
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = br
	ag = Fn10003(m, b+416)
	a = m.M
	if ag != 0 {
		goto g
	}
	goto d
	goto d
}
func Fn7487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var ae, b, af, ag, v, ah, ai, aj, ak, al, am, w, e, an, x, j int32
	var ao, ap, aq, y, k, ar, as, at, z, l, au, av, f, aw, ax, ay int32
	var A, n, az, aA, g int32
	var c, B, C, D, aB, aC, aD, aE, aF, aG, aH, aI, E, aJ, aK, o int64
	var aL, aM, aN, F, aO, aP, aQ, G, H, aR, aS, aT, aU, aV, aW, aX int64
	var aY, I, p, aZ, a0, a1, J, a2, a3, a4, a5, a6, a7, a8, a9, K int64
	var q, ba, bb, bc, L, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, N int64
	var O, bn, bo, bp, bq, br, h, P, bs, bt, bu, bv, bw, bx, by, bz int64
	var r, Q, bA, R, bB, S, T, bC, U, V, W, s, bD, t, X, Y float64
	var bE, u, Z, bF, aa, ab, ac, bG, bH, bI, i, ad, d float64
	ae = m.G0
	b = ae - 2720
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(af-(b+656)) < 131073 {
		goto h
	}
	Fn8678(m, b+656)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
h:
	c = 0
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
	r = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if B != 1 {
		goto o
	}
	Q = float64(0)
	if base.F64_ne(r, Q) != 0 {
		R = r
		goto i
	}
	d = Q
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2720
	return
a:
	return
c:
	d = float64(0)
	goto b
j:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aI
	Fn9878(m, b+640, b+432, b+416)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = int64(*(*uint32)(unsafe.Add(a, uint32(b)+648)))
	if E != 72 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+640))
	al = *(*int32)(unsafe.Add(a, uint32(ak+base.I32_trunc_sat_f64_u(bB))))
	T = base.F64_convert_i32_u(al)
q:
	if base.F64_eq(T, float64(1)) != 0 {
		goto c
	}
k:
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aN
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	e = w + l1
	bC = *(*float64)(unsafe.Add(a, uint32(e)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bC
	F = int64(*(*uint8)(unsafe.Add(a, uint32(e)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = F
	aO = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aQ
	Fn9878(m, b+528, b+384, b+368)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = *(*int64)(unsafe.Add(a, uint32(b)+536))
	V = *(*float64)(unsafe.Add(a, uint32(b)+528))
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if H != 1 {
		goto r
	}
	W = float64(0)
	if G != 1 {
		d = W
		goto b
	}
	if base.F64_eq(U, V) != 0 {
		goto d
	}
	d = W
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_add(R, float64(-1))
	goto j
o:
	v = base.I32_wrap_i64(B)
	switch v + -1 {
	case 0:
		goto s
	default:
	case 3:
		goto l
	}
t:
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	Fn9067(m, b+2704, b+448)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	R = bA
	goto i
l:
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	D = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = D
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = C
	Fn9070(m, b+624, 1, b+480, b+464)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto j
s:
	if base.I32_trunc_sat_f64_u(r) == 0 {
		goto c
	}
	if v != 4 {
		goto t
	}
	goto l
u:
	if base.I32_wrap_i64(o) != 1 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(S) == 1 {
		goto c
	}
	goto k
p:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aK
	Fn9872(m, b+2704, b+400)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aL
	S = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if o != 1 {
		goto u
	}
	T = S
	goto q
d:
	bD = *(*float64)(unsafe.Add(a, uint32(e)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bD
	I = int64(*(*uint8)(unsafe.Add(a, uint32(e)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	t = *(*float64)(unsafe.Add(a, uint32(l5)))
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a1
	Fn9878(m, b+512, b+288, b+272)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = t
	J = *(*int64)(unsafe.Add(a, uint32(b)+520))
	X = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if p != 1 {
		goto v
	}
	Y = float64(0)
	if J != 1 {
		d = Y
		goto b
	}
	if base.F64_eq(t, X) != 0 {
		goto e
	}
	d = Y
	goto b
r:
	x = base.I32_wrap_i64(G)
	j = base.I32_wrap_i64(H)
	if j&-129 != 67 {
		goto w
	}
	if x&-129 == 67 {
		goto x
	}
w:
	s = float64(0)
	if j != x {
		d = s
		goto b
	}
	if j != 4 {
		goto y
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	ao = Fn10146(m, b+352, b+336)
	a = m.M
	if ao == 0 {
		goto d
	}
	d = s
	goto b
y:
	if base.I32_trunc_sat_f64_u(U) != base.I32_trunc_sat_f64_u(V) {
		d = s
		goto b
	}
	goto d
x:
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	ap = Fn10130(m, b+320, b+304)
	a = m.M
	if ap == 0 {
		goto c
	}
	goto d
e:
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e)+432)))
	bE = *(*float64)(unsafe.Add(a, uint32(e)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = K
	u = *(*float64)(unsafe.Add(a, uint32(l6)))
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	bc = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	Fn9878(m, b+496, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = u
	L = *(*int64)(unsafe.Add(a, uint32(b)+504))
	Z = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if q != 1 {
		goto z
	}
	f = base.B2i32(L == 1) & base.F64_eq(u, Z)
g:
	if f != 0 {
		goto A
	}
	d = base.F64_convert_i32_u(f)
	goto b
v:
	y = base.I32_wrap_i64(J)
	k = base.I32_wrap_i64(p)
	if k&-129 != 67 {
		goto B
	}
	if y&-129 == 67 {
		goto C
	}
B:
	if k != y {
		goto c
	}
	if k != 4 {
		goto D
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	ar = Fn10146(m, b+256, b+240)
	a = m.M
	if ar != 0 {
		goto c
	}
	goto e
C:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a9
	as = Fn10130(m, b+224, b+208)
	a = m.M
	if as == 0 {
		goto c
	}
	goto e
D:
	if base.I32_trunc_sat_f64_u(t) != base.I32_trunc_sat_f64_u(X) {
		goto c
	}
	goto e
z:
	z = base.I32_wrap_i64(L)
	l = base.I32_wrap_i64(q)
	if l&-129 != 67 {
		goto E
	}
	if z&-129 == 67 {
		bd = *(*int64)(unsafe.Add(a, uint32(b)+2712))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
		be = *(*int64)(unsafe.Add(a, uint32(b)+2704))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
		bf = *(*int64)(unsafe.Add(a, uint32(b)+496))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
		bg = *(*int64)(unsafe.Add(a, uint32(b)+504))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
		au = Fn10130(m, b+128, b+112)
		a = m.M
		f = au
		goto g
	}
E:
	if l != z {
		goto c
	}
	if l == 4 {
		bh = *(*int64)(unsafe.Add(a, uint32(b)+2712))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
		bi = *(*int64)(unsafe.Add(a, uint32(b)+2704))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
		bj = *(*int64)(unsafe.Add(a, uint32(b)+496))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
		bk = *(*int64)(unsafe.Add(a, uint32(b)+504))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = bk
		av = Fn10146(m, b+160, b+144)
		a = m.M
		f = base.B2i32(av == 0)
		goto g
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(u) == base.I32_trunc_sat_f64_u(Z))
	goto g
A:
	if E != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	bF = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aw = *(*int32)(unsafe.Add(a, uint32(w+base.I32_trunc_sat_f64_u(bF))))
	aa = base.F64_convert_i32_u(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aa
	ac = aa
G:
	if base.F64_eq(ac, float64(5)) != 0 {
		goto m
	}
n:
	br = int64(*(*uint8)(unsafe.Add(a, uint32(e)+464)))
	bI = *(*float64)(unsafe.Add(a, uint32(e)+456))
	h = br
	i = bI
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = i
	ad = *(*float64)(unsafe.Add(a, uint32(l7)))
	P = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if P != 1 {
		goto I
	}
	g = base.B2i32(h == 1) & base.F64_eq(ad, i)
f:
	d = base.F64_convert_i32_s(g)
	goto b
m:
	bG = *(*float64)(unsafe.Add(a, uint32(e)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bG
	O = int64(*(*uint8)(unsafe.Add(a, uint32(e)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	bn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	Fn9878(m, b+2704, b+80, b+64)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	bH = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	h = bq
	i = bH
	goto H
J:
	if base.I32_wrap_i64(N) != 1 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(ab) != 5 {
		goto n
	}
	goto m
F:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	Fn9872(m, b+576, b+96)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+576))
	N = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if N != 1 {
		goto J
	}
	ac = ab
	goto G
I:
	A = base.I32_wrap_i64(h)
	n = base.I32_wrap_i64(P)
	if n&-129 != 67 {
		goto K
	}
	if A&-129 == 67 {
		bs = *(*int64)(unsafe.Add(a, uint32(l7)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
		bt = *(*int64)(unsafe.Add(a, uint32(l7)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
		bu = *(*int64)(unsafe.Add(a, uint32(b)+2704))
		*(*int64)(unsafe.Add(a, uint32(b))) = bu
		bv = *(*int64)(unsafe.Add(a, uint32(b)+2712))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
		az = Fn10130(m, b+16, b)
		a = m.M
		g = az
		goto f
	}
K:
	if n != A {
		g = 0
		goto f
	}
	if n == 4 {
		bw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
		bx = *(*int64)(unsafe.Add(a, uint32(l7)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
		by = *(*int64)(unsafe.Add(a, uint32(b)+2704))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
		bz = *(*int64)(unsafe.Add(a, uint32(b)+2712))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
		aA = Fn10146(m, b+48, b+32)
		a = m.M
		g = base.B2i32(aA == 0)
		goto f
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(ad) == base.I32_trunc_sat_f64_u(i))
	goto f
}
func Fn8050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, b, O, P, Q, l, h, R, S, T, U, n, o, i, p, q int32
	var r, c, V, W, X, s, Y, Z, aa, ab, f, ac, ad, ae, af, t int32
	var j, ag, ah, u, ai, aj int32
	var e, ak, al, am, an, ao, ap, v, w, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, k, d, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, x, y, aU, z, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, A, B, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, C, bg, bh, D, E, F, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, G, H, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, bH int64
	var I, J, bI, g, bJ, bK, K, L float64
	N = m.G0
	b = N - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+720)) < 131073 {
		goto k
	}
	Fn8678(m, b+720)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
k:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ap
	Fn8048(m, b+704, l1, b+544, b+528, b+512)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	I = *(*float64)(unsafe.Add(a, uint32(l3)))
	J = *(*float64)(unsafe.Add(a, uint32(b)+704))
	w = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if w != 1 {
		goto n
	}
	if v != 1 {
		goto b
	}
	if base.F64_ne(J, I) != 0 {
		goto b
	}
e:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aD
	Fn8049(m, b+704, l1, b+432, b+416, b+400)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = base.I32_trunc_sat_f64_u(bI)
	i = n + o
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	q = U
o:
	k = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if p != 72 {
		goto p
	}
	if k != 1 {
		goto f
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto l
	}
	c = base.I32_trunc_sat_f64_u(g)
q:
	if 2147483646 < uint32(c) {
		goto m
	}
	if base.F64_ne(g, base.F64_convert_i32_u(c)) != 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(V) <= uint32(c) {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(W) <= uint32(c) {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = *(*int64)(unsafe.Add(a, uint32(n+X+c<<3)))
	if d == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(d) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
h:
	y = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = y
	aU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aU
	if base.I32_wrap_i64(y) != 0 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(o)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	Fn9424(m, b+672, b+288, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
s:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aX
	f = 1
i:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	ac = Fn10129(m, b+272, 111648, 1)
	a = m.M
	if ac != 0 {
		goto t
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
j:
	m.G0 = b + 2768
	return
a:
	return
b:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH
	goto j
n:
	l = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto u
	}
	if l&-129 == 67 {
		goto v
	}
u:
	if h != l {
		goto b
	}
	if h != 4 {
		goto w
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = at
	R = Fn10146(m, b+496, b+480)
	a = m.M
	if R != 0 {
		goto b
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(J) != base.I32_trunc_sat_f64_u(I) {
		goto b
	}
	goto e
v:
	au = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	S = Fn10130(m, b+464, b+448)
	a = m.M
	if S != 0 {
		goto e
	}
	goto b
c:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	goto j
x:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = G
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = H
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	by = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	Fn8046(m, b+672, l1, b+80, b+64, b+48, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	Fn8047(m, l0, l1, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto j
g:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = x
	goto h
f:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aR
	Fn9878(m, b+640, b+352, b+336)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aT
	f = base.B2i32(k == 1)
	goto i
p:
	if p&-129 != 67 {
		goto f
	}
	if k != 1 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	Fn9060(m, b+640, b+384, b+368)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aN
	f = 1
	goto i
l:
	if base.F64_gt(g, float64(0)) != 0 {
		goto y
	}
	r = 0
z:
	c = r
	goto q
y:
	r = -1
	goto z
m:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	Fn9878(m, b+688, b+320, b+304)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = 1
	goto i
r:
	if d&4398046511104 != 0 {
		s = b + 640
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto h
t:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a3
	if f == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_add(bJ, float64(1))
B:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	bb = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bd
	Fn8049(m, b+656, l1, b+224, b+208, b+192)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bf
	if f == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	bK = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_add(bK, float64(1))
D:
	K = *(*float64)(unsafe.Add(a, uint32(b)+656))
	E = *(*int64)(unsafe.Add(a, uint32(b)+600))
	L = *(*float64)(unsafe.Add(a, uint32(b)+592))
	F = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if F != 1 {
		goto E
	}
	if E != 1 {
		goto d
	}
	if base.F64_eq(K, L) != 0 {
		goto c
	}
d:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = br
	u = 1
	if q&u == 0 {
		q = u
		goto o
	}
	goto x
A:
	A = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = A
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = B
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	Fn9558(m, b+640, b+256, b+240)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a7
	goto B
C:
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	bg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	D = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn9558(m, b+592, b+176, b+160)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto D
E:
	t = base.I32_wrap_i64(E)
	j = base.I32_wrap_i64(F)
	if j&-129 != 67 {
		goto F
	}
	if t&-129 == 67 {
		goto G
	}
F:
	if j != t {
		goto d
	}
	if j != 4 {
		goto H
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	ag = Fn10146(m, b+144, b+128)
	a = m.M
	if ag == 0 {
		goto c
	}
	goto d
H:
	if base.I32_trunc_sat_f64_u(K) == base.I32_trunc_sat_f64_u(L) {
		goto c
	}
	goto d
G:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	ah = Fn10130(m, b+112, b+96)
	a = m.M
	if ah == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn8360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var af, b, ag, ah, ai, A, p, c, aj, B, ak, al, e, am, an, ao int32
	var ap, aq, ar, as, at int32
	var j, C, D, q, au, av, aw, ax, r, ay, az, E, aA, aB, aC, F int64
	var aD, k, G, H, aE, s, aF, l, I, J, K, aG, t, L, N, O int64
	var aH, u, P, Q, R, aI, v, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var w, aS, n, S, T, U, aT, x, V, W, X, aU, y, Y, Z, aa int64
	var aV, z, aW, aX, aY, aZ, a0, a1, a2, a3, a4, ab, ac, o, ad, ae int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var f, bh, bi, bj, bk, d, bl, g, bm, h, i, bn float64
	af = m.G0
	b = af - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ag-(b+592)) < 131073 {
		goto h
	}
	Fn8678(m, b+592)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(C) != 0 {
		q = C
		goto o
	}
	D = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	q = D
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if ai != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
p:
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ax
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = 4
	Fn9120(m, b+544, A)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+544))
	c = p + base.I32_trunc_sat_f64_u(bh)
	bi = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bi
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = f
	aj = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681798026639966208
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(r)
	ay = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ay)
	bj = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bj
	az = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(az)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	if B != 0 {
		goto q
	}
	ak = Fn10115(m, 182864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(ak)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	aA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	Fn9394(m, b+496, b+304, 2169240, b+288)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
r:
	e = p + l1
	bk = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bk
	F = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	aD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	k = *(*int64)(unsafe.Add(a, uint32(b)+552))
	d = *(*float64)(unsafe.Add(a, uint32(b)+544))
	Fn10157(m, b+560, b+272, 102760, 2781096)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = H
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aE
	bl = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	Fn10157(m, b+496, b+256, 134064, 2781168)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	aF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	g = *(*float64)(unsafe.Add(a, uint32(b)+560))
	I = s + -1
	if 3 < uint64(I) {
		goto b
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto s
	}
	J = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(J) {
		goto t
	}
	K = J
u:
	t = K
i:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	L = k + -1
	if 3 < uint64(L) {
		goto c
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto v
	}
	N = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(N) {
		goto w
	}
	O = N
x:
	u = O
j:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674220624
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = u
	P = r + -1
	if 3 < uint64(P) {
		goto d
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto y
	}
	Q = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(Q) {
		goto z
	}
	R = Q
A:
	v = R
k:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = v
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	Fn9895(m, b+496, b+240, b+224, b+208, 5, b+424)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aP
	bm = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bm
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	Fn10157(m, b+496, b+192, 134080, 2781240)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aS
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+560))
	S = w + -1
	if 3 < uint64(S) {
		goto e
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto B
	}
	T = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(T) {
		goto C
	}
	U = T
D:
	x = U
l:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	V = k + -1
	if 3 < uint64(V) {
		goto f
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto E
	}
	W = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(W) {
		goto F
	}
	X = W
G:
	y = X
m:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674220608
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	Y = q + -1
	if 3 < uint64(Y) {
		goto g
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto H
	}
	Z = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(Z) {
		goto I
	}
	aa = Z
J:
	z = aa
n:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	aW = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	Fn9895(m, b+496, b+176, b+160, b+144, 5, b+352)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a2
	bn = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bn
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	Fn10157(m, b+496, b+128, 134096, 2781312)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ac
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	ae = 4683847516314140672
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	a9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	Fn9924(m, b+496, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if at == 0 {
		goto K
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn10004(m, l0, b+16, b)
	a = m.M
L:
	m.G0 = b + 2640
	return
a:
	return
q:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(B)
	goto r
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
s:
	if base.F64_ge(g, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
M:
	aG = Fn9997(m, g)
	a = m.M
	t = aG
	goto i
t:
	K = 9221120237041090560
	goto u
c:
	u = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
v:
	if base.F64_ge(d, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
N:
	aH = Fn9997(m, d)
	a = m.M
	u = aH
	goto j
w:
	O = 9221120237041090560
	goto x
d:
	v = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
y:
	if base.F64_ge(f, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
O:
	aI = Fn9997(m, f)
	a = m.M
	v = aI
	goto k
z:
	R = 9221120237041090560
	goto A
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
B:
	if base.F64_ge(h, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
P:
	aT = Fn9997(m, h)
	a = m.M
	x = aT
	goto l
C:
	U = 9221120237041090560
	goto D
f:
	y = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto m
E:
	if base.F64_ge(d, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto f
	}
Q:
	aU = Fn9997(m, d)
	a = m.M
	y = aU
	goto m
F:
	X = 9221120237041090560
	goto G
g:
	z = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
H:
	if base.F64_ge(i, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
R:
	aV = Fn9997(m, i)
	a = m.M
	z = aV
	goto n
I:
	aa = 9221120237041090560
	goto J
K:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto L
}
func Fn8724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, w, aa, ab, ac, ad, x, y, ae, af, o, ag, z, ah, f, A int64
	var ai, aj, ak, B, al, am, an, C, ao, ap, aq, D, ar, as, at, au int64
	var E, av, aw, ax, ay, az, aA, aB, aC, aD, s, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, F, aT, aU, aV, G, aW int64
	var aX, aY, H, I, J, aZ, a0, a1, a2, a3, a4, a5, K, a6, a7, L int64
	var a8, a9, ba, bb int64
	var bc, a, bd, be, bf, bg, bh, p, t, bi, N, i, e, bj, bk, bl int32
	var O, j, bm, bn, bo, P, bp, bq, br, bs, bt, Q, q, bu, R, u int32
	var bv, bw, bx, by, bz, bA int32
	var r, v, bB, S, g, d, bC, T, U, k, V, W, l, h, bD, X float64
	var Y, n, Z float64
	c = 0
	bc = m.G0
	a = bc - 752
	m.G0 = a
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
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c
	bd = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if bd != 0 {
		goto m
	}
	w = 0
	*(*int64)(unsafe.Add(b, uint32(l3)+8)) = w
	*(*int64)(unsafe.Add(b, uint32(l3))) = w
m:
	aa = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ab
	Fn8723(m, a+736, a+512)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ad
	Fn9188(m, a+608, a+496)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if bg != 6 {
		goto n
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+608))
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = x
	y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = y
	ae = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = y
	Fn9145(m, a+608, a+480, a+464)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(a)+608))
	o = *(*int64)(unsafe.Add(b, uint32(a)+616))
	if base.I32_wrap_i64(o) != 72 {
		goto d
	}
	ag = int64(*(*uint32)(unsafe.Add(b, uint32(a)+744)))
	if ag != 72 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	t = base.I32_trunc_sat_f64_u(v)
	bi = *(*int32)(unsafe.Add(b, uint32(p+t)+12))
	if bi != 0 {
		goto d
	}
	z = 72
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = z
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = base.F64_convert_i32_u(t)
	bB = *(*float64)(unsafe.Add(b, uint32(a)+736))
	N = base.I32_trunc_sat_f64_u(bB)
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = base.F64_convert_i32_u(N)
	if base.F64_gt(r, float64(0)) == 0 {
		goto o
	}
	i = p + N
	S = float64(0)
	e = 0
	g = S
	d = S
p:
	bj = *(*int32)(unsafe.Add(b, uint32(i)))
	if uint32(bj) <= uint32(e) {
		goto e
	}
	bk = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if uint32(bk) <= uint32(e) {
		goto e
	}
	bl = *(*int32)(unsafe.Add(b, uint32(i)+4))
	ah = *(*int64)(unsafe.Add(b, uint32(p+bl+e<<3)))
	if ah == 0 {
		goto e
	}
	if -1 < e {
		j = e
		goto q
	}
	if base.F64_gt(g, float64(0)) != 0 {
		goto r
	}
	O = 0
s:
	j = O
q:
	if 2147483646 < uint32(j) {
		goto i
	}
	if base.F64_ne(g, base.F64_convert_i32_u(j)) != 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(b, uint32(i)))
	if uint32(bm) <= uint32(j) {
		goto f
	}
	bn = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if uint32(bn) <= uint32(j) {
		goto f
	}
	bo = *(*int32)(unsafe.Add(b, uint32(i)+4))
	f = *(*int64)(unsafe.Add(b, uint32(p+bo+j<<3)))
	if f == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = f
g:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = as
u:
	at = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = au
v:
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = g
	E = 1
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = E
	av = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = E
	aC = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aD
	Fn9933(m, a+608, a+144, a+128, a+112, a+96, a+80)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = s
	aE = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aE
	if 1 < uint64(s+-1) {
		goto w
	}
	T = *(*float64)(unsafe.Add(b, uint32(a)+672))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto j
	}
	k = d
b:
	R = e + 1
	if R < e {
		goto x
	}
	u = R
y:
	V = base.F64_convert_i32_s(u)
	if base.F64_gt(r, V) != 0 {
		e = u
		g = V
		d = k
		goto p
	}
o:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aS
z:
	m.G0 = a + 752
	return
a:
	return
d:
	if base.F64_gt(r, float64(0)) == 0 {
		goto A
	}
	W = float64(0)
	l = W
	h = W
B:
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = l
	F = 1
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = F
	aT = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = F
	aV = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aV
	Fn9189(m, a+608, a+448, a+432)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bD = *(*float64)(unsafe.Add(b, uint32(a)+608))
	if base.F64_eq(bD, float64(0)) != 0 {
		n = h
		goto c
	}
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = l
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = G
	aW = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = G
	aY = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aY
	Fn9193(m, a+608, a+416, a+400)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = I
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = l
	J = 1
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = J
	aZ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = H
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = J
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a5
	Fn9933(m, a+656, a+384, a+368, a+352, a+336, a+320)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+664))
	if 1 < uint64(K+-1) {
		goto C
	}
	X = *(*float64)(unsafe.Add(b, uint32(a)+656))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto h
	}
	n = h
c:
	Z = base.F64_add(l, float64(1))
	if base.F64_lt(Z, r) != 0 {
		l = Z
		h = n
		goto B
	}
A:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(b, uint32(l0))) = v
	goto z
n:
	Fn10017(m, 42, 47872)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = D
	goto g
e:
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = g
	B = 1
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = B
	al = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = B
	an = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = an
	Fn9189(m, a+608, a+208, a+192)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(b, uint32(a)+608))
	if base.F64_eq(bC, float64(0)) != 0 {
		k = d
		goto b
	}
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = g
	C = 1
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = C
	ao = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	aq = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aq
	Fn9290(m, a+688, a+176, a+160)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto v
r:
	O = -1
	goto s
i:
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = g
	A = 1
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = A
	ai = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = A
	ak = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ak
	Fn9290(m, a+672, a+240, a+224)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto u
t:
	if f&4398046511104 != 0 {
		P = a + 608
		*(*int64)(unsafe.Add(b, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto g
j:
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto k
	}
	q = base.I32_trunc_sat_f64_u(d)
D:
	if 2147483646 < uint32(q) {
		goto l
	}
	if base.F64_ne(d, base.F64_convert_i32_u(q)) != 0 {
		goto l
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a))) = aI
	Fn10112(m, t, q, a)
	b = m.M
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aK
E:
	k = base.F64_add(d, float64(1))
	goto b
w:
	if s == 0 {
		k = d
		goto b
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aG
	bt = Fn10003(m, a+64)
	b = m.M
	if bt == 0 {
		k = d
		goto b
	}
	goto j
k:
	if base.F64_gt(d, float64(0)) != 0 {
		goto F
	}
	Q = 0
G:
	q = Q
	goto D
F:
	Q = -1
	goto G
l:
	aL = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aQ
	Fn9292(m, a+640, a+48, a+32, a+16)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto E
x:
	u = 2147483647
	goto y
h:
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = o
	L = 1
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = L
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ba
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = h
	bb = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bb
	Fn9291(m, a+608, a+288, a+272, a+256)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	n = base.F64_add(h, float64(1))
	goto c
C:
	if K == 0 {
		n = h
		goto c
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = a7
	bz = Fn10003(m, a+304)
	b = m.M
	if bz == 0 {
		n = h
		goto c
	}
	goto h
	goto h
}
func Fn9219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bD, b, bE, ak, bF, bG, bH, bI, al, bJ, bK, i, am, an, bL, c int32
	var ao, ap, aq, bM, bN, w, d, q, L, N, j, ar, x, as, bO, bP int32
	var at, au, r, O, bQ, av, bR, aw, P, Q, y, ax, ay, az, z, R int32
	var A, bS, aA, s, aB, aC, bT, aD, aE, bU, aF, S, bV, bW, aG, T int32
	var aH, aI, t, aJ, bX, bY, U, V, W, bZ, aK, b0, k, b1, aL, b2 int32
	var b3, b4, B, X, b5, b6, aM, aN, aO, aP, aQ, l, b7, Y, Z, b8 int32
	var aR, n, aa, aS, aT, C, D, ab, b9, aU, E, ac, o, ca, cb, cc int32
	var cd, ce, u, aV, F, ad, cf, aW, aX, aY, aZ, cg, ae, a0, a1, a2 int32
	var a3, a4, a5, a6, ch, a7, a8, a9, af, ci, G, ba, cj, bb, bc, ck int32
	var bd, be, ag, ah, cl, v, bf, bg, bh, bi, bj, cm, cn, bk, bl, co int32
	var bm, bn, bo, cp, cq, bp, cr, cs, ct, cu, cv, bq, br int32
	var cw, cx, bs, cy, cz, cA, cB, cC, cD, cE, ai, bt, cF, f, bu, H int64
	var cG, cH, cI, cJ, bv, cK, cL, bw, cM, cN, bx, cO, cP, by, cQ, cR int64
	var cS, cT, cU, bz, bA, I int64
	var cV, cW, bB, J, cX, bC, g, cY, h, p, cZ, aj, K, e float64
	bD = m.G0
	b = bD - 256
	m.G0 = b
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cx
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bs
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cy
	ak = base.I32_wrap_i64(bs)
	if ak == 7 {
		goto g
	}
	if ak != 33 {
		goto t
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cA
	Fn9297(m, b+224, b+176)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+232))
	cV = *(*float64)(unsafe.Add(a, uint32(b)+224))
	ai = cB
	bB = cV
u:
	if base.I32_wrap_i64(ai) == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = bB
v:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bt
	cF = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cF
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = base.I32_trunc_sat_f64_u(J)
	am = 2147483647
	if uint32(i) < uint32(am) {
		goto w
	}
	an = am
x:
	bL = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bu = f & 4294967295
	cX = *(*float64)(unsafe.Add(a, uint32(b)+208))
	H = bt
	bC = cX
	ao = bL
y:
	g = float64(0)
	if H == 0 {
		e = g
		goto c
	}
	ap = base.I32_trunc_sat_f64_u(bC)
	if H != 7 {
		goto z
	}
	if ap == 0 {
		e = g
		goto c
	}
z:
	aq = base.I32_wrap_i64(H)
	if aq == 7 {
		goto A
	}
	if aq == 33 {
		e = g
		goto c
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cH
	Fn9295(m, b+192, b+144)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
B:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bN != 7 {
		e = g
		goto c
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+192))
	w = base.I32_trunc_sat_f64_u(cY)
	if w == 0 {
		goto a
	}
	d = c + w
	q = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if q != 0 {
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = L * 20
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = N + j
	if bu != 5 {
		goto D
	}
	if N < 1 {
		goto a
	}
	x = j
E:
	as = c + x
	bO = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if bO != an {
		goto F
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(as+18))))
	if bP&255 == 5 {
		k = x
		goto d
	}
F:
	at = x + 20
	if at < ar {
		x = at
		goto E
	}
a:
	bp = c + w
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(bp)+5)))
	if bz == 0 {
		goto G
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	I = bz
	K = base.F64_convert_i32_s(cr)
H:
	bq = base.I32_trunc_sat_f64_u(K)
	if base.B2i32(I != 7)|base.B2i32(bq != 0) != 1 {
		goto I
	}
	if bq == ap {
		e = g
		goto c
	}
I:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = K
	br = ao + 1
	if br != 10000 {
		H = I
		bC = K
		ao = br
		goto y
	}
	e = g
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 256
	return
h:
	Fn9435(m, b+240, bE)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	goto v
g:
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	cW = *(*float64)(unsafe.Add(a, uint32(b)+240))
	al = bI + base.I32_trunc_sat_f64_u(cW)
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(al)+5)))
	bJ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	ai = cE
	bB = base.F64_convert_i32_s(bJ)
	goto u
t:
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cD
	Fn9295(m, b+240, b+160)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bH != 7 {
		goto h
	}
	goto g
b:
	return
w:
	an = i
	goto x
A:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cJ
	goto B
i:
	bg = bf & 65535
	if bg != 0 {
		goto J
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bi = v * 20
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c+bh+bi+16))))
	if bj&1 == 0 {
		bl = bj
		goto j
	}
	bm = bi + 8
	bn = bh
K:
	bo = *(*int32)(unsafe.Add(a, uint32(c+bm+bn)+4))
	if bo == 0 {
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(bo)
	by = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cU
	Fn9870(m, b+240, b+32, b+16, b)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	e = float64(1)
	goto c
e:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	v = ah + -1
	bf = cl
	goto i
l:
	if ag == 0 {
		goto a
	}
	ah = ag
	goto e
m:
	if base.F64_lt(p, float64(0)) != 0 {
		goto L
	}
	bd = 2147483647
M:
	if base.F64_ne(p, p) != 0 {
		goto N
	}
	be = bd
O:
	ag = be
	goto l
C:
	if bu != 5 {
		goto P
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if aL == 0 {
		goto a
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[58]))
	b4 = *(*int32)(unsafe.Add(a, uint32(c+b3+q*24)+8))
	B = c + 17 + b4
	X = b2
Q:
	b5 = *(*int32)(unsafe.Add(a, uint32(B+-5)))
	if b5 != i {
		goto R
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if b6&255 == 5 {
		v = X
		bf = q
		goto i
	}
R:
	aM = X + 1
	if aL != aM {
		B = B + 12
		X = aM
		goto Q
	}
	goto a
d:
	if k == 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = base.F64_add(base.F64_div(base.F64_convert_i32_s(k-b1), float64(20)), float64(1))
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto m
	}
	ag = base.I32_trunc_sat_f64_s(p)
	goto l
D:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if au&8 != 0 {
		goto S
	}
	if N < 1 {
		goto a
	}
	r = j
T:
	O = c + r
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if bQ != l3 {
		goto U
	}
	av = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if av == i {
		k = r
		goto d
	}
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(O+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(av)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bv
	cK = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cL
	bR = Fn10130(m, b+64, b+48)
	a = m.M
	if bR != 0 {
		k = r
		goto d
	}
U:
	aw = r + 20
	if aw < ar {
		r = aw
		goto T
	}
	goto a
S:
	if au&32 == 0 {
		goto V
	}
	P = c + j
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+19)))
	y = Q & 31
	ax = int32(1) << (uint(Q) % 32)
	if ax < 16 {
		z = 0
		goto n
	}
	if 15 < uint32(y) {
		goto W
	}
	h = base.F64_convert_i32_u(int32(5) << (uint(y) % 32))
X:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto o
	}
	z = base.I32_trunc_sat_f64_s(h)
n:
	R = int32(int64(P) + int64(int32(20)<<(uint(Q)%32)))
	if z == 0 {
		goto Y
	}
	base.MemoryFill(m, R, int32(0), z)
Y:
	if L < 1 {
		goto Z
	}
	A = 0
aa:
	bS = *(*int32)(unsafe.Add(a, uint32(P+A*20)))
	aA = bS
ab:
	s = aA & int32(int64(int32(2)<<(uint(y)%32))+int64(int32(-1)))
	if ax < 32769 {
		goto ac
	}
	aB = 2
	aC = R + int32(uint32(s)>>(uint(aB)%32))*20 + s<<(uint(aB)%32)&12
	bT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bT != 0 {
		goto p
	}
	aD = A + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	S = aD
ad:
	if S != L {
		A = S
		goto aa
	}
Z:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bW = bV & 223
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bW)
V:
	aG = c + j
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+19)))
	aH = int32(int64(aG) + int64(int32(20)<<(uint(T)%32)))
	aI = l3
ae:
	t = aI & int32(int64(int32(2)<<(uint(T)%32))+int64(int32(-1)))
	if int32(1)<<(uint(T)%32) < 32769 {
		goto af
	}
	aJ = 2
	bX = *(*int32)(unsafe.Add(a, uint32(aH+int32(uint32(t)>>(uint(aJ)%32))*20+t<<(uint(aJ)%32)&12)))
	U = bX
ag:
	if U == 0 {
		goto a
	}
	V = j + -20 + U*20
	W = c + V
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if bZ != l3 {
		goto ah
	}
	aK = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aK == i {
		k = V
		goto d
	}
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(W)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(aK)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bw
	cM = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cN
	b0 = Fn10130(m, b+96, b+80)
	a = m.M
	if b0 != 0 {
		k = V
		goto d
	}
ah:
	aI = t + 1
	goto ae
o:
	if base.F64_lt(h, float64(0)) != 0 {
		goto ai
	}
	ay = 2147483647
aj:
	if base.F64_ne(h, h) != 0 {
		goto ak
	}
	az = ay
al:
	z = az
	goto n
W:
	h = base.F64_convert_i32_s(int32(10) << (uint(y) % 32))
	goto X
ai:
	ay = -2147483648
	goto aj
ak:
	az = 0
	goto al
am:
	aF = A + 1
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(aF)
	S = aF
	goto ad
p:
	aA = s + 1
	goto ab
ac:
	aE = R + s>>3*20 + s<<1&14
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if bU == 0 {
		goto am
	}
	goto p
af:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(aH+t>>3*20+t<<1&14))))
	U = bY
	goto ag
P:
	if q == 1 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, _consts[58]))
	aO = q * 24
	aP = aN + aO
	aQ = c + aP
	l = int32(*(*uint16)(unsafe.Add(a, uint32(aQ)+6)))
	if 11 < uint32(l) {
		goto an
	}
	if l == 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	Y = c + b7 + 8
	Z = 0
ao:
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b8 == l3 {
		goto ap
	}
	aR = Z + 1
	if l != aR {
		Y = Y + 12
		Z = aR
		goto ao
	}
	goto a
q:
	cj = *(*int32)(unsafe.Add(a, uint32(c+ba+aO)+8))
	bb = c + cj + G*12
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc == i {
		ah = G
		goto e
	}
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(bb+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(bc)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bx
	cO = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cP
	ck = Fn10130(m, b+128, b+112)
	a = m.M
	if ck == 0 {
		goto a
	}
	ah = G
	goto e
ap:
	G = Z + 1
	ba = aN
	goto q
an:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = n + aP
	aS = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	C = 32
aq:
	D = C << 1
	if C < l<<1 {
		C = D
		goto aq
	}
	ab = C + -1
	if aS != 0 {
		a0 = aS
		goto ar
	}
	if uint32(D) < 8193 {
		goto as
	}
	b9 = Fn10019(m, D, 0)
	a = m.M
	u = b9
f:
	aV = 2147483647
	if uint32(u) < uint32(aV) {
		goto at
	}
	F = aV
au:
	if l < 1 {
		goto av
	}
	ad = 0
aw:
	cf = *(*int32)(unsafe.Add(a, uint32(n+aT+8+ad*12)))
	aW = cf
ax:
	aX = aW & ab
	aY = 1
	aZ = n + F + aX<<(uint(aY)%32)
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	if cg != 0 {
		aW = aX + aY
		goto ax
	}
	ae = ad + 1
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(ae)
	if ae < l {
		ad = ae
		goto aw
	}
av:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = F
	a0 = F
ar:
	a1 = n + a0
	a2 = l3 & ab
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a1+a2<<1))))
	if a3 == 0 {
		goto r
	}
	a4 = a3
	a5 = a2
ay:
	a6 = a4 & 65535
	ch = *(*int32)(unsafe.Add(a, uint32(n+aT+-4+a6*12)))
	if ch == l3 {
		goto az
	}
	a7 = 1
	a8 = (a5 + a7) & ab
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a1+a8<<(uint(a7)%32)))))
	if a9 == 0 {
		goto r
	}
	a4 = a9
	a5 = a8
	goto ay
s:
	if af == 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, _consts[58]))
	G = af
	ba = ci
	goto q
as:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>3))+uint32(_consts[59]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[60]))))
	ac = aU * 12
	o = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[61])))
	ca = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[62])))
	if uint32(ca) <= uint32(o) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[61]))) = o + E
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[63]))
	cd = 254
	*(*uint8)(unsafe.Add(a, uint32(cc+int32(uint32(o)>>4)))) = uint8(cd)
	if E == cb {
		u = o
		goto f
	}
	base.MemoryFill(m, n+o, int32(0), E)
	u = o
	goto f
aA:
	ce = Fn10019(m, E, 0)
	a = m.M
	u = ce
	goto f
at:
	F = u
	goto au
r:
	af = 0
	goto s
az:
	af = a6
	goto s
L:
	bd = -2147483648
	goto M
N:
	be = 0
	goto O
k:
	cZ = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_eq(cZ, float64(0)) != 0 {
		e = float64(1)
		goto c
	}
	Fn10017(m, 42, 3504)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	co = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = v<<3 + v&-8 + 8
	bn = co
	goto K
j:
	if bl&8 != 0 {
		e = g
		goto c
	}
	goto k
J:
	cm = *(*int32)(unsafe.Add(a, _consts[58]))
	cn = *(*int32)(unsafe.Add(a, uint32(c+cm+bg*24)+8))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c+cn+v*12+16))))
	if bk&1 != 0 {
		goto aB
	}
	bl = bk
	goto j
G:
	cs = Fn9364(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	if cs == w {
		aj = float64(0)
		goto aC
	}
	cu = Fn9364(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	aj = base.F64_convert_i32_u(cu)
aC:
	bA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aj
	I = bA
	K = aj
	goto H
}
func Fn9251(m *base.Module, l0 int32) int32 {
	a := m.M
	var iB, c, b, b3, b4, iC, iD, r, iE, b5, aW, iF, b6, s, iG, iH int32
	var b7, b8, iI, iJ, b9, iK, ca, cb, cc, iL, iM, iN, ax, ay, cd, az int32
	var k, ce, aX, aY, cf, cg, ch, iO, ci, cj, ck, cl, cm, cn, co, cp int32
	var t, cq, aZ, a0, iP, iQ, aA, a1, iR, cr, aB, a2, a3, cs, ct, cu int32
	var iS, iT, cv, cw, cx, cy, cz, iU, iV, cA, aC, cB, cC, a4, aD, a5 int32
	var iW, iX, iY, cD, cE, cF, cG, iZ, i0, cH, cI, a6, cJ, cK, cL, cM int32
	var i1, i2, u, i3, cN, a7, i4, cO, v, i5, i6, cP, cQ, i7, i8, g int32
	var i9, cR, cS, cT, ja, cU, cV, jb, w, cW, a8, jc, cX, x, jd, je int32
	var cY, cZ, jf, jg, jh, c0, c1, c2, ji, c3, c4, jj, y, c5, a9, jk int32
	var c6, z, jl, jm, c7, c8, jn, jo, jp, c9, da, db, jq, dc, dd, jr int32
	var A, de, ba, js, df, B, jt, ju, dg, dh, jv, jw, jx, di, dj, dk int32
	var jy, jz, dl, dm, dn, jA, jB, C, jC, do, bb, jD, dp, D, jE, jF int32
	var dq, dr, jG, jH, jI, ds, dt, du, jJ, dv, dw, jK, E, dx, bc, jL int32
	var dy, F, jM, jN, dz, dA, jO, jP, jQ, dB, dC, dD, jR, jS, l, dE int32
	var jT, bd, be, dF, n, bf, dG, jU, dH, G, dI, dJ, dK, dL, dM, dN int32
	var dO, jV, dP, dQ, bg, dR, dS, dT, dU, dV, bh, jW, aE, aF, dW, aG int32
	var o, dX, bi, bj, dY, dZ, d0, jX, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var aH, d9, bk, bl, bm, jY, jZ, aI, bn, j0, ea, aJ, bo, bp, eb, ec int32
	var ed, j1, j2, ee, ef, eg, eh, ei, j3, j4, ej, aK, ek, el, bq, aL int32
	var br, j5, j6, j7, em, en, eo, ep, j8, j9, eq, er, bs, es, et, eu int32
	var ev, ka, kb, H, kc, ew, bt, kd, ex, I, ke, kf, ey, ez, kg, kh int32
	var d, ki, eA, eB, eC, kj, eD, eE, kk, J, eF, bu, kl, eG, K, km int32
	var kn, eH, eI, ko, kp, kq, eJ, eK, eL, kr, eM, eN, ks, L, eO, bv int32
	var kt, eP, N, ku, kv, eQ, eR, kw, kx, ky, eS, eT, eU, kz, eV, eW int32
	var kA, O, eX, bw, kB, eY, P, kC, kD, eZ, e0, kE, kF, kG, e1, e2 int32
	var e3, kH, e4, e5, kI, Q, e6, bx, kJ, e7, R, kK, kL, e8, e9, kM int32
	var kN, kO, fa, fb, fc, kP, fd, fe, kQ, S, ff, by, kR, fg, T, kS int32
	var kT, fh, fi, kU, kV, kW, fj, fk, fl, kX, fm, fn, kY, U, fo, bz int32
	var kZ, fp, V, k0, k1, fq, fr, k2, k3, k4, fs, ft, fu, k5, fv, fw int32
	var k6, W, fx, bA, k7, fy, X, k8, k9, fz, fA, la, lb, lc, fB, fC int32
	var fD, ld, fE, fF, le, Y, fG, bB, lf, fH, Z, lg, lh, fI, fJ, li int32
	var lj, lk, fK, fL, fM, ll, fN, fO, lm, aa, fP, bC, ln, fQ, ab, lo int32
	var lp, fR, fS, lq, lr, ls, fT, fU, fV, lt, lu, fW, lv, bD, bE, fX int32
	var p, bF, fY, lw, fZ, ac, f0, f1, f2, f3, f4, f5, f6, lx, f7, f8 int32
	var bG, f9, ga, gb, gc, gd, bH, ly, aM, aN, ge, aO, q, gf, bI, bJ int32
	var gg, gh, gi, lz, gj, gk, gl, gm, gn, gp, gq, gr, ad, gs, bK, bL int32
	var lA, lB, aP, bM, lC, gt, aQ, bN, bO, gu, gv, gw, lD, lE, gx, gy int32
	var gz, gA, gB, lF, lG, gC, aR, gD, gE, bP, aS, bQ, lH, lI, lJ, gF int32
	var gG, gH, gI, lK, lL, gJ, gK, bR, gL, gM, gN, gO, lM, lN, lO, ae int32
	var lP, lQ, lR, lS, lT, lU, lV, lW, gP, gQ, gR, lX, lY, af, lZ, l1 int32
	var l2, l3, l4, l5, l6, l7, gS, gT, gU, h, gV, i, l8, f, gW, gX int32
	var gY, gZ, bS, g0, g1, l9, ma, mb, j, mc, md, aT, g2, g3, aU, g4 int32
	var me, aV, bT, bU, g5, g6, g7, mf, mg, g8, g9, ha, hb, hc, mh, mi int32
	var hd, bV, he, bW, hf, hg, mj, mk, hh, hi, hj, hk, hl, ml, mm, hm int32
	var hn, ho, bX, hp, hq, hr, e, mn, mo, mp int32
	var ag, hs, ht, mq, mr, ms, bY, hu, hv, mt, mu, ah, hw, hx, mv, ai float64
	var hy, hz, mw, aj, hA, hB, mx, ak, hC, hD, my, al, hE, hF, mz, am float64
	var hG, hH, mA, mB, mC, mD, bZ, hI, hJ, mE, mF, an, hK, hL, mG, ao float64
	var hM, hN, mH, ap, hO, hP, mI, aq, hQ, hR, mJ, ar, hS, hT, mK, as float64
	var hU, hV, mL, at, hW, hX, mM, au, hY, hZ, mN, av, h0, h1, mO, aw float64
	var h2, h3, mP, mQ, mR, mS, b0, h4, h5, mT, mU, mV, mW, mX, mY, mZ float64
	var m0, m1, m2, m3, m4, m5, m6, m7, b1, h6, b2, m8 float64
	var m9, h7, na, h8, nb, h9, nc, ia, nd, ib, ne, ic, nf, id, ng, ie int64
	var nh, ig, ni, ih, nj, ii, nk, ij, nl, ik, nm, il, nn, im, no, in int64
	var np, io, ip, iq, nq, nr, ns, nt, nu, nv, ir, is, it, iu, iv, iw int64
	var ix, iy, iz, iA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iC, iI, iJ, iL, iN, iS, iU, iW, iZ, i1, i7, i8, ja, jf, jg, ji
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jn, jo, jq, jv, jw, jA, jG, jH, jJ, jO, jP, jR, jT, jW, j1, j3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = j5, j8, ka, kg, kh, kj, ko, kp, kr, kw, kx, kz, kE, kF, kH, kM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kN, kP, kU, kV, kX, k2, k3, k5, la, lb, ld, li, lj, ll, lq, lr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lt, lv, ly, lD, lF, lH, lK, lO, lR, lU, lY, l2, l5, mf, mh, mj
	_ = ml
	iB = m.G0
	c = iB - 160
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, _consts[64]))
	if l0|32 != 100 {
		goto af
	}
	b3 = 1
	b4 = c + 144
	iC = 0
	iD = m.G0
	r = iD - 16
	m.G0 = r
	iE = *(*int32)(unsafe.Add(a, _consts[64]))
	b5 = (iE + b3) << 3
	aW = *(*int32)(unsafe.Add(a, _consts[65]))
	if b5 <= aW {
		goto ag
	}
	if aW != 0 {
		goto ah
	}
	ag = float64(4096)
ai:
	if base.F64_gt(ag, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(ag, float64(2.147483648e+09)) == 0 {
		goto d
	}
	b6 = base.I32_trunc_sat_f64_s(ag)
aj:
	s = b6
ak:
	if s < b5 {
		s = s << 1
		goto ak
	}
	Fn8829(m, r, s)
	a = m.M
	m9 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	hs = *(*float64)(unsafe.Add(a, uint32(r)))
	ht = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(ht, float64(0)) != 0 {
		goto e
	}
	iG = 0
	iH = *(*int32)(unsafe.Add(a, _consts[64]))
	b7 = iH << 3
	if b7 == iG {
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, b8+base.I32_trunc_sat_f64_u(hs), b8+base.I32_trunc_sat_f64_u(ht), b7)
e:
	*(*int64)(unsafe.Add(a, _consts[67])) = m9
	iI = 0
	*(*float64)(unsafe.Add(a, _consts[66])) = hs
	*(*int32)(unsafe.Add(a, _consts[65])) = s
ag:
	h7 = 0
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = h7
	*(*int64)(unsafe.Add(a, uint32(b4))) = h7
	m.G0 = r + 16
	iJ = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	iK = *(*int32)(unsafe.Add(a, _consts[64]))
	mq = *(*float64)(unsafe.Add(a, _consts[66]))
	ca = iK<<3 + base.I32_trunc_sat_f64_u(mq)
	cb = 2147483647
	if uint32(ca) < uint32(cb) {
		goto al
	}
	cc = cb
am:
	*(*int64)(unsafe.Add(a, uint32(b9+cc))) = 244813135920
	iL = 0
	iM = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = iM + 1
	if l0 != 68 {
		e = b3
		goto a
	}
	iN = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	mr = *(*float64)(unsafe.Add(a, _consts[66]))
	ay = base.I32_trunc_sat_f64_u(mr)
	cd = ax + ay
	az = ax + (ay + b<<3)
	k = b
	ce = b
an:
	aX = k << 3
	aY = *(*int32)(unsafe.Add(a, uint32(az+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(az)))
	if k <= b {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cd+aX+-4)))
	if cg+1 < cf {
		goto f
	}
	if aY <= cg {
		t = k
		goto g
	}
	ch = aX + -8
	iO = *(*int32)(unsafe.Add(a, uint32(cd+ch)))
	ci = ch + ay
	cj = 2147483647
	if uint32(ci) < uint32(cj) {
		goto ao
	}
	ck = cj
ap:
	cl = ax + ck
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(cl))) = iO
	t = k
g:
	cq = ce + 1
	if cq < 1+b {
		az = az + 8
		k = t
		ce = cq
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = t
	aZ = t - b
	a0 = 1114111
	iP = 0
	iQ = m.G0
	aA = iQ - 16
	m.G0 = aA
	a1 = *(*int32)(unsafe.Add(a, _consts[64]))
	if aZ < 1 {
		aD = iP
		a5 = a1
		goto h
	}
	iR = 0
	cr = *(*int32)(unsafe.Add(a, _consts[1]))
	ms = *(*float64)(unsafe.Add(a, _consts[66]))
	aB = cr + b<<3
	a2 = b + 1
	a3 = iR
	cs = a1
	bY = ms
aq:
	ct = base.I32_trunc_sat_f64_u(bY)
	cu = *(*int32)(unsafe.Add(a, uint32(aB+ct)))
	if cu <= a3 {
		aC = cs
		hv = bY
		cB = ct
		goto ar
	}
	Fn8835(m, aA, 1)
	a = m.M
	iS = 0
	iT = *(*int32)(unsafe.Add(a, _consts[64]))
	hu = *(*float64)(unsafe.Add(a, _consts[66]))
	cv = base.I32_trunc_sat_f64_u(hu)
	cw = iT<<3 + cv
	cx = 2147483647
	if uint32(cw) < uint32(cx) {
		goto as
	}
	cy = cx
at:
	cz = cr + cy
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = cu + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = a3
	iU = 0
	iV = *(*int32)(unsafe.Add(a, _consts[64]))
	cA = iV + 1
	*(*int32)(unsafe.Add(a, _consts[64])) = cA
	aC = cA
	hv = hu
	cB = cv
ar:
	cC = *(*int32)(unsafe.Add(a, uint32(aB+cB+4)))
	a4 = cC + 1
	if a0 <= cC {
		aD = a4
		a5 = aC
		goto h
	}
	if a2 < aZ+b {
		aB = aB + 8
		a2 = a2 + 1
		a3 = a4
		cs = aC
		bY = hv
		goto aq
	}
	aD = a4
	a5 = aC
h:
	if a0 < aD {
		cI = a5
		goto au
	}
	Fn8835(m, aA, 1)
	a = m.M
	iW = 0
	iX = *(*int32)(unsafe.Add(a, _consts[1]))
	iY = *(*int32)(unsafe.Add(a, _consts[64]))
	mt = *(*float64)(unsafe.Add(a, _consts[66]))
	cD = iY<<3 + base.I32_trunc_sat_f64_u(mt)
	cE = 2147483647
	if uint32(cD) < uint32(cE) {
		goto av
	}
	cF = cE
aw:
	cG = iX + cF
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(cG))) = aD
	iZ = 0
	i0 = *(*int32)(unsafe.Add(a, _consts[64]))
	cH = i0 + 1
	*(*int32)(unsafe.Add(a, _consts[64])) = cH
	cI = cH
au:
	m.G0 = aA + 16
	a6 = cI - a1
	cJ = a6 << 3
	if cJ == 0 {
		goto ax
	}
	mu = *(*float64)(unsafe.Add(a, _consts[66]))
	cK = b9 + base.I32_trunc_sat_f64_u(mu)
	cL = 3
	base.MemoryCopy(m, cK+b<<(uint(cL)%32), cK+(aZ+b)<<(uint(cL)%32), cJ)
ax:
	*(*int32)(unsafe.Add(a, _consts[64])) = a6 + b
	e = a6
a:
	m.G0 = c + 160
	return e
ay:
	iz = 195
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = iz
	iA = 4676285625094111232
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = iA
	*(*int64)(unsafe.Add(a, uint32(c))) = iA
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = iz
	Fn9243(m, c, c)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ix = 195
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = ix
	iy = 4676280127535972352
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = iy
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = iy
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ix
	Fn9243(m, c, c+48)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	iv = 195
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = iv
	iw = 4673014578001477632
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = iw
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = iw
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = iv
	Fn9243(m, c, c+64)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	switch base.I32_rotl(l0+-83, int32(30)) {
	case 0, 8:
		goto az
	case 1, 9:
		goto aA
	default:
	}
	gO = -1
	if l0|32 != 112 {
		e = gO
		goto a
	}
	lM = 0
	lN = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if lN&144 == lM {
		e = gO
		goto a
	}
	lO = 0
	ae = *(*int32)(unsafe.Add(a, _consts[69]))
	lP = *(*int32)(unsafe.Add(a, _consts[70]))
	if lP <= ae {
		goto j
	}
	lQ = *(*int32)(unsafe.Add(a, _consts[70]))
	if lQ <= ae {
		gP = -1
		goto k
	}
	mV = *(*float64)(unsafe.Add(a, _consts[71]))
	if base.F64_eq(mV, float64(0)) != 0 {
		goto aB
	}
	lR = 0
	lS = *(*int32)(unsafe.Add(a, _consts[1]))
	mW = *(*float64)(unsafe.Add(a, _consts[72]))
	lT = int32(*(*uint16)(unsafe.Add(a, uint32(lS+base.I32_trunc_sat_f64_u(mW)+ae<<1)+4)))
	gQ = lT
aC:
	if gQ != 123 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = ae + 1
	gR = Fn9253(m)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto c
	}
	lY = 0
	af = *(*int32)(unsafe.Add(a, _consts[69]))
	lZ = *(*int32)(unsafe.Add(a, _consts[70]))
	if lZ <= af {
		goto i
	}
	l1 = *(*int32)(unsafe.Add(a, _consts[70]))
	if l1 <= af {
		gS = -1
		goto l
	}
	mY = *(*float64)(unsafe.Add(a, _consts[71]))
	if base.F64_eq(mY, float64(0)) != 0 {
		goto aD
	}
	l2 = 0
	l3 = *(*int32)(unsafe.Add(a, _consts[1]))
	mZ = *(*float64)(unsafe.Add(a, _consts[72]))
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(l3+base.I32_trunc_sat_f64_u(mZ)+af<<1)+4)))
	gT = l4
aE:
	if gT != 125 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = af + 1
	if l0 != 80 {
		e = gR
		goto a
	}
	ip = 1
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = ip
	iq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = iq
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = iq
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ip
	nq = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = nq
	nr = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = nr
	gU = 32
	h = c + gU
	gV = 16
	i = c + gV
	l8 = m.G0
	f = l8 - gU
	m.G0 = f
	ns = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(f))) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = nv
	gW = Fn10151(m, f+gV, f)
	a = m.M
	if gW != 2 {
		j = gW
		goto b
	}
	ir = int64(*(*uint32)(unsafe.Add(a, uint32(h)+8)))
	if ir != 2 {
		is = ir
		goto aF
	}
	m1 = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(m1))
	is = 1
aF:
	it = int64(*(*uint32)(unsafe.Add(a, uint32(i)+8)))
	if it != 2 {
		iu = it
		goto aG
	}
	m2 = *(*float64)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(m2))
	iu = 1
aG:
	gX = base.I32_wrap_i64(iu)
	gY = base.I32_wrap_i64(is)
	if gY&-129 != 67 {
		goto m
	}
	if gX != 1 {
		goto m
	}
	m3 = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_eq(m3, float64(0)) != 0 {
		goto aH
	}
	j = 0
b:
	m.G0 = f + 32
	if j == 0 {
		goto ay
	}
	mc = 0
	md = m.G0
	aT = md - 16
	m.G0 = aT
	g2 = Fn9248(m, b, gR)
	a = m.M
	g3 = g2 + b
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	g4 = *(*int32)(unsafe.Add(a, _consts[64]))
	if g2 < 1 {
		hg = mc
		goto n
	}
	me = 0
	m7 = *(*float64)(unsafe.Add(a, _consts[66]))
	aV = aU + b<<3
	bT = me
	bU = b + 1
	b1 = m7
	g5 = g4
aI:
	g6 = base.I32_trunc_sat_f64_u(b1)
	g7 = *(*int32)(unsafe.Add(a, uint32(aV+g6)))
	if g7 <= bT {
		b2 = b1
		bV = g5
		he = g6
		goto aJ
	}
	Fn8835(m, aT, 1)
	a = m.M
	mf = 0
	mg = *(*int32)(unsafe.Add(a, _consts[64]))
	h6 = *(*float64)(unsafe.Add(a, _consts[66]))
	g8 = base.I32_trunc_sat_f64_u(h6)
	g9 = mg<<3 + g8
	ha = 2147483647
	if uint32(g9) < uint32(ha) {
		goto aK
	}
	hb = ha
aL:
	hc = aU + hb
	*(*int32)(unsafe.Add(a, uint32(hc)+4)) = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = bT
	mh = 0
	mi = *(*int32)(unsafe.Add(a, _consts[64]))
	hd = mi + 1
	*(*int32)(unsafe.Add(a, _consts[64])) = hd
	b2 = h6
	bV = hd
	he = g8
aJ:
	bW = *(*int32)(unsafe.Add(a, uint32(aV+he+4)))
	hf = bW + 1
	if 1114110 < bW {
		goto aM
	}
	if bU < g3 {
		aV = aV + 8
		bT = hf
		bU = bU + 1
		b1 = b2
		g5 = bV
		goto aI
	}
aM:
	if bW < 1114111 {
		hg = hf
		goto n
	}
	hn = base.I32_trunc_sat_f64_u(b2)
	ho = bV
aN:
	bX = ho - g4
	hp = bX << 3
	if hp == 0 {
		goto aO
	}
	hq = aU + hn
	hr = 3
	base.MemoryCopy(m, hq+b<<(uint(hr)%32), hq+g3<<(uint(hr)%32), hp)
aO:
	*(*int32)(unsafe.Add(a, _consts[64])) = bX + b
	m.G0 = aT + 16
	e = bX
	goto a
d:
	iF = Fn10005(m, ag)
	a = m.M
	b6 = iF
	goto aj
ah:
	ag = base.F64_convert_i32_s(aW)
	goto ai
al:
	cc = ca
	goto am
f:
	cm = aX + ay
	cn = 2147483647
	if uint32(cm) < uint32(cn) {
		goto aP
	}
	co = cn
aQ:
	cp = ax + co
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(cp))) = cf
	t = k + 1
	goto g
ao:
	ck = ci
	goto ap
aP:
	co = cm
	goto aQ
as:
	cy = cw
	goto at
av:
	cF = cD
	goto aw
az:
	ev = c + 144
	ka = 0
	kb = m.G0
	H = kb - 16
	m.G0 = H
	kc = *(*int32)(unsafe.Add(a, _consts[64]))
	ew = (kc + 1) << 3
	bt = *(*int32)(unsafe.Add(a, _consts[65]))
	if ew <= bt {
		goto aR
	}
	if bt != 0 {
		goto aS
	}
	an = float64(4096)
aT:
	if base.F64_gt(an, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(an, float64(2.147483648e+09)) == 0 {
		goto o
	}
	ex = base.I32_trunc_sat_f64_s(an)
aU:
	I = ex
aV:
	if I < ew {
		I = I << 1
		goto aV
	}
	Fn8829(m, H, I)
	a = m.M
	ng = *(*int64)(unsafe.Add(a, uint32(H)+8))
	hK = *(*float64)(unsafe.Add(a, uint32(H)))
	hL = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(hL, float64(0)) != 0 {
		goto p
	}
	ke = 0
	kf = *(*int32)(unsafe.Add(a, _consts[64]))
	ey = kf << 3
	if ey == ke {
		goto p
	}
	ez = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ez+base.I32_trunc_sat_f64_u(hK), ez+base.I32_trunc_sat_f64_u(hL), ey)
p:
	*(*int64)(unsafe.Add(a, _consts[67])) = ng
	kg = 0
	*(*float64)(unsafe.Add(a, _consts[66])) = hK
	*(*int32)(unsafe.Add(a, _consts[65])) = I
aR:
	ie = 0
	*(*int64)(unsafe.Add(a, uint32(ev)+8)) = ie
	*(*int64)(unsafe.Add(a, uint32(ev))) = ie
	m.G0 = H + 16
	kh = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ki = *(*int32)(unsafe.Add(a, _consts[64]))
	mG = *(*float64)(unsafe.Add(a, _consts[66]))
	eA = ki<<3 + base.I32_trunc_sat_f64_u(mG)
	eB = 2147483647
	if uint32(eA) < uint32(eB) {
		goto aW
	}
	eC = eB
aX:
	*(*int64)(unsafe.Add(a, uint32(d+eC))) = 55834574857
	kj = 0
	eD = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = eD + 1
	eE = c + 144
	kk = m.G0
	J = kk - 16
	m.G0 = J
	eF = (eD + 2) << 3
	bu = *(*int32)(unsafe.Add(a, _consts[65]))
	if eF <= bu {
		goto aY
	}
	if bu != 0 {
		goto aZ
	}
	ao = float64(4096)
a0:
	if base.F64_gt(ao, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(ao, float64(2.147483648e+09)) == 0 {
		goto q
	}
	eG = base.I32_trunc_sat_f64_s(ao)
a1:
	K = eG
a2:
	if K < eF {
		K = K << 1
		goto a2
	}
	Fn8829(m, J, K)
	a = m.M
	nh = *(*int64)(unsafe.Add(a, uint32(J)+8))
	hM = *(*float64)(unsafe.Add(a, uint32(J)))
	hN = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(hN, float64(0)) != 0 {
		goto r
	}
	km = 0
	kn = *(*int32)(unsafe.Add(a, _consts[64]))
	eH = kn << 3
	if eH == km {
		goto r
	}
	eI = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, eI+base.I32_trunc_sat_f64_u(hM), eI+base.I32_trunc_sat_f64_u(hN), eH)
r:
	*(*int64)(unsafe.Add(a, _consts[67])) = nh
	ko = 0
	*(*float64)(unsafe.Add(a, _consts[66])) = hM
	*(*int32)(unsafe.Add(a, _consts[65])) = K
aY:
	ig = 0
	*(*int64)(unsafe.Add(a, uint32(eE)+8)) = ig
	*(*int64)(unsafe.Add(a, uint32(eE))) = ig
	m.G0 = J + 16
	kp = 0
	kq = *(*int32)(unsafe.Add(a, _consts[64]))
	mH = *(*float64)(unsafe.Add(a, _consts[66]))
	eJ = kq<<3 + base.I32_trunc_sat_f64_u(mH)
	eK = 2147483647
	if uint32(eJ) < uint32(eK) {
		goto a3
	}
	eL = eK
a4:
	*(*int64)(unsafe.Add(a, uint32(d+eL))) = 137438953504
	kr = 0
	eM = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = eM + 1
	eN = c + 144
	ks = m.G0
	L = ks - 16
	m.G0 = L
	eO = (eM + 2) << 3
	bv = *(*int32)(unsafe.Add(a, _consts[65]))
	if eO <= bv {
		goto a5
	}
	if bv != 0 {
		goto a6
	}
	ap = float64(4096)
a7:
	if base.F64_gt(ap, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(ap, float64(2.147483648e+09)) == 0 {
		goto s
	}
	eP = base.I32_trunc_sat_f64_s(ap)
a8:
	N = eP
a9:
	if N < eO {
		N = N << 1
		goto a9
	}
	Fn8829(m, L, N)
	a = m.M
	ni = *(*int64)(unsafe.Add(a, uint32(L)+8))
	hO = *(*float64)(unsafe.Add(a, uint32(L)))
	hP = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(hP, float64(0)) != 0 {
		goto t
	}
	ku = 0
	kv = *(*int32)(unsafe.Add(a, _consts[64]))
	eQ = kv << 3
	if eQ == ku {
		goto t
	}
	eR = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, eR+base.I32_trunc_sat_f64_u(hO), eR+base.I32_trunc_sat_f64_u(hP), eQ)
t:
	*(*int64)(unsafe.Add(a, _consts[67])) = ni
	kw = 0
	*(*float64)(unsafe.Add(a, _consts[66])) = hO
	*(*int32)(unsafe.Add(a, _consts[65])) = N
a5:
	ih = 0
	*(*int64)(unsafe.Add(a, uint32(eN)+8)) = ih
	*(*int64)(unsafe.Add(a, uint32(eN))) = ih
	m.G0 = L + 16
	kx = 0
	ky = *(*int32)(unsafe.Add(a, _consts[64]))
	mI = *(*float64)(unsafe.Add(a, _consts[66]))
	eS = ky<<3 + base.I32_trunc_sat_f64_u(mI)
	eT = 2147483647
	if uint32(eS) < uint32(eT) {
		goto ba
	}
	eU = eT
bb:
	*(*int64)(unsafe.Add(a, uint32(d+eU))) = 687194767520
	kz = 0
	eV = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = eV + 1
	eW = c + 144
	kA = m.G0
	O = kA - 16
	m.G0 = O
	eX = (eV + 2) << 3
	bw = *(*int32)(unsafe.Add(a, _consts[65]))
	if eX <= bw {
		goto bc
	}
	if bw != 0 {
		goto bd
	}
	aq = float64(4096)
be:
	if base.F64_gt(aq, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(aq, float64(2.147483648e+09)) == 0 {
		goto u
	}
	eY = base.I32_trunc_sat_f64_s(aq)
bf:
	P = eY
bg:
	if P < eX {
		P = P << 1
		goto bg
	}
	Fn8829(m, O, P)
	a = m.M
	nj = *(*int64)(unsafe.Add(a, uint32(O)+8))
	hQ = *(*float64)(unsafe.Add(a, uint32(O)))
	hR = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(hR, float64(0)) != 0 {
		goto v
	}
	kC = 0
	kD = *(*int32)(unsafe.Add(a, _consts[64]))
	eZ = kD << 3
	if eZ == kC {
		goto v
	}
	e0 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, e0+base.I32_trunc_sat_f64_u(hQ), e0+base.I32_trunc_sat_f64_u(hR), eZ)
v:
	*(*int64)(unsafe.Add(a, _consts[67])) = nj
	kE = 0
	*(*float64)(unsafe.Add(a, _consts[66])) = hQ
	*(*int32)(unsafe.Add(a, _consts[65])) = P
bc:
	ii = 0
	*(*int64)(unsafe.Add(a, uint32(eW)+8)) = ii
	*(*int64)(unsafe.Add(a, uint32(eW))) = ii
	m.G0 = O + 16
	kF = 0
	kG = *(*int32)(unsafe.Add(a, _consts[64]))
	mJ = *(*float64)(unsafe.Add(a, _consts[66]))
	e1 = kG<<3 + base.I32_trunc_sat_f64_u(mJ)
	e2 = 2147483647
	if uint32(e1) < uint32(e2) {
		goto bh
	}
	e3 = e2
bi:
	*(*int64)(unsafe.Add(a, uint32(d+e3))) = 24739011630720
	kH = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = e4 + 1
	e5 = c + 144
	kI = m.G0
	Q = kI - 16
	m.G0 = Q
	e6 = (e4 + 2) << 3
	bx = *(*int32)(unsafe.Add(a, _consts[65]))
	if e6 <= bx {
		goto bj
	}
	if bx != 0 {
		goto bk
	}
	ar = float64(4096)
bl:
	if base.F64_gt(ar, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(ar, float64(2.147483648e+09)) == 0 {
		goto w
	}
	e7 = base.I32_trunc_sat_f64_s(ar)
bm:
	R = e7
bn:
	if R < e6 {
		R = R << 1
		goto bn
	}
	Fn8829(m, Q, R)
	a = m.M
	nk = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	hS = *(*float64)(unsafe.Add(a, uint32(Q)))
	hT = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(hT, float64(0)) != 0 {
		goto x
	}
	kK = 0
	kL = *(*int32)(unsafe.Add(a, _consts[64]))
	e8 = kL << 3
	if e8 == kK {
		goto x
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, e9+base.I32_trunc_sat_f64_u(hS), e9+base.I32_trunc_sat_f64_u(hT), e8)
x:
	*(*int64)(unsafe.Add(a, _consts[67])) = nk
	kM = 0
	*(*float64)(unsafe.Add(a, _consts[66])) = hS
	*(*int32)(unsafe.Add(a, _consts[65])) = R
bj:
	ij = 0
	*(*int64)(unsafe.Add(a, uint32(e5)+8)) = ij
	*(*int64)(unsafe.Add(a, uint32(e5))) = ij
	m.G0 = Q + 16
	kN = 0
	kO = *(*int32)(unsafe.Add(a, _consts[64]))
	mK = *(*float64)(unsafe.Add(a, _consts[66]))
	fa = kO<<3 + base.I32_trunc_sat_f64_u(mK)
	fb = 2147483647
	if uint32(fa) < uint32(fb) {
		goto bo
	}
	fc = fb
bp:
	*(*int64)(unsafe.Add(a, uint32(d+fc))) = 35227321769984
	kP = 0
	fd = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = fd + 1
	fe = c + 144
	kQ = m.G0
	S = kQ - 16
	m.G0 = S
	ff = (fd + 2) << 3
	by = *(*int32)(unsafe.Add(a, _consts[65]))
	if ff <= by {
		goto bq
	}
	if by != 0 {
		goto br
	}
	as = float64(4096)
bs:
	if base.F64_gt(as, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(as, float64(2.147483648e+09)) == 0 {
		goto y
	}
	fg = base.I32_trunc_sat_f64_s(as)
bt:
	T = fg
bu:
	if T < ff {
		T = T << 1
		goto bu
	}
	Fn8829(m, S, T)
	a = m.M
	nl = *(*int64)(unsafe.Add(a, uint32(S)+8))
	hU = *(*float64)(unsafe.Add(a, uint32(S)))
	hV = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(hV, float64(0)) != 0 {
		goto z
	}
	kS = 0
	kT = *(*int32)(unsafe.Add(a, _consts[64]))
	fh = kT << 3
	if fh == kS {
		goto z
	}
	fi = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, fi+base.I32_trunc_sat_f64_u(hU), fi+base.I32_trunc_sat_f64_u(hV), fh)
z:
	*(*int64)(unsafe.Add(a, _consts[67])) = nl
	kU = 0
	*(*float64)(unsafe.Add(a, _consts[66])) = hU
	*(*int32)(unsafe.Add(a, _consts[65])) = T
bq:
	ik = 0
	*(*int64)(unsafe.Add(a, uint32(fe)+8)) = ik
	*(*int64)(unsafe.Add(a, uint32(fe))) = ik
	m.G0 = S + 16
	kV = 0
	kW = *(*int32)(unsafe.Add(a, _consts[64]))
	mL = *(*float64)(unsafe.Add(a, _consts[66]))
	fj = kW<<3 + base.I32_trunc_sat_f64_u(mL)
	fk = 2147483647
	if uint32(fj) < uint32(fk) {
		goto bv
	}
	fl = fk
bw:
	*(*int64)(unsafe.Add(a, uint32(d+fl))) = 35360465756200
	kX = 0
	fm = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = fm + 1
	fn = c + 144
	kY = m.G0
	U = kY - 16
	m.G0 = U
	fo = (fm + 2) << 3
	bz = *(*int32)(unsafe.Add(a, _consts[65]))
	if fo <= bz {
		goto bx
	}
	if bz != 0 {
		goto by
	}
	at = float64(4096)
bz:
	if base.F64_gt(at, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(at, float64(2.147483648e+09)) == 0 {
		goto A
	}
	fp = base.I32_trunc_sat_f64_s(at)
bA:
	V = fp
bB:
	if V < fo {
		V = V << 1
		goto bB
	}
	Fn8829(m, U, V)
	a = m.M
	nm = *(*int64)(unsafe.Add(a, uint32(U)+8))
	hW = *(*float64)(unsafe.Add(a, uint32(U)))
	hX = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(hX, float64(0)) != 0 {
		goto B
	}
	k0 = 0
	k1 = *(*int32)(unsafe.Add(a, _consts[64]))
	fq = k1 << 3
	if fq == k0 {
		goto B
	}
	fr = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, fr+base.I32_trunc_sat_f64_u(hW), fr+base.I32_trunc_sat_f64_u(hX), fq)
B:
	*(*int64)(unsafe.Add(a, _consts[67])) = nm
	k2 = 0
	*(*float64)(unsafe.Add(a, _consts[66])) = hW
	*(*int32)(unsafe.Add(a, _consts[65])) = V
bx:
	il = 0
	*(*int64)(unsafe.Add(a, uint32(fn)+8)) = il
	*(*int64)(unsafe.Add(a, uint32(fn))) = il
	m.G0 = U + 16
	k3 = 0
	k4 = *(*int32)(unsafe.Add(a, _consts[64]))
	mM = *(*float64)(unsafe.Add(a, _consts[66]))
	fs = k4<<3 + base.I32_trunc_sat_f64_u(mM)
	ft = 2147483647
	if uint32(fs) < uint32(ft) {
		goto bC
	}
	fu = ft
bD:
	*(*int64)(unsafe.Add(a, uint32(d+fu))) = 35386235559983
	k5 = 0
	fv = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = fv + 1
	fw = c + 144
	k6 = m.G0
	W = k6 - 16
	m.G0 = W
	fx = (fv + 2) << 3
	bA = *(*int32)(unsafe.Add(a, _consts[65]))
	if fx <= bA {
		goto bE
	}
	if bA != 0 {
		goto bF
	}
	au = float64(4096)
bG:
	if base.F64_gt(au, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(au, float64(2.147483648e+09)) == 0 {
		goto C
	}
	fy = base.I32_trunc_sat_f64_s(au)
bH:
	X = fy
bI:
	if X < fx {
		X = X << 1
		goto bI
	}
	Fn8829(m, W, X)
	a = m.M
	nn = *(*int64)(unsafe.Add(a, uint32(W)+8))
	hY = *(*float64)(unsafe.Add(a, uint32(W)))
	hZ = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(hZ, float64(0)) != 0 {
		goto D
	}
	k8 = 0
	k9 = *(*int32)(unsafe.Add(a, _consts[64]))
	fz = k9 << 3
	if fz == k8 {
		goto D
	}
	fA = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, fA+base.I32_trunc_sat_f64_u(hY), fA+base.I32_trunc_sat_f64_u(hZ), fz)
D:
	*(*int64)(unsafe.Add(a, _consts[67])) = nn
	la = 0
	*(*float64)(unsafe.Add(a, _consts[66])) = hY
	*(*int32)(unsafe.Add(a, _consts[65])) = X
bE:
	im = 0
	*(*int64)(unsafe.Add(a, uint32(fw)+8)) = im
	*(*int64)(unsafe.Add(a, uint32(fw))) = im
	m.G0 = W + 16
	lb = 0
	lc = *(*int32)(unsafe.Add(a, _consts[64]))
	mN = *(*float64)(unsafe.Add(a, _consts[66]))
	fB = lc<<3 + base.I32_trunc_sat_f64_u(mN)
	fC = 2147483647
	if uint32(fB) < uint32(fC) {
		goto bJ
	}
	fD = fC
bK:
	*(*int64)(unsafe.Add(a, uint32(d+fD))) = 35592393990239
	ld = 0
	fE = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = fE + 1
	fF = c + 144
	le = m.G0
	Y = le - 16
	m.G0 = Y
	fG = (fE + 2) << 3
	bB = *(*int32)(unsafe.Add(a, _consts[65]))
	if fG <= bB {
		goto bL
	}
	if bB != 0 {
		goto bM
	}
	av = float64(4096)
bN:
	if base.F64_gt(av, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(av, float64(2.147483648e+09)) == 0 {
		goto E
	}
	fH = base.I32_trunc_sat_f64_s(av)
bO:
	Z = fH
bP:
	if Z < fG {
		Z = Z << 1
		goto bP
	}
	Fn8829(m, Y, Z)
	a = m.M
	no = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	h0 = *(*float64)(unsafe.Add(a, uint32(Y)))
	h1 = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(h1, float64(0)) != 0 {
		goto F
	}
	lg = 0
	lh = *(*int32)(unsafe.Add(a, _consts[64]))
	fI = lh << 3
	if fI == lg {
		goto F
	}
	fJ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, fJ+base.I32_trunc_sat_f64_u(h0), fJ+base.I32_trunc_sat_f64_u(h1), fI)
F:
	*(*int64)(unsafe.Add(a, _consts[67])) = no
	li = 0
	*(*float64)(unsafe.Add(a, _consts[66])) = h0
	*(*int32)(unsafe.Add(a, _consts[65])) = Z
bL:
	in = 0
	*(*int64)(unsafe.Add(a, uint32(fF)+8)) = in
	*(*int64)(unsafe.Add(a, uint32(fF))) = in
	m.G0 = Y + 16
	lj = 0
	lk = *(*int32)(unsafe.Add(a, _consts[64]))
	mO = *(*float64)(unsafe.Add(a, _consts[66]))
	fK = lk<<3 + base.I32_trunc_sat_f64_u(mO)
	fL = 2147483647
	if uint32(fK) < uint32(fL) {
		goto bQ
	}
	fM = fL
bR:
	*(*int64)(unsafe.Add(a, uint32(d+fM))) = 52776558145536
	ll = 0
	fN = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = fN + 1
	fO = c + 144
	lm = m.G0
	aa = lm - 16
	m.G0 = aa
	fP = (fN + 2) << 3
	bC = *(*int32)(unsafe.Add(a, _consts[65]))
	if fP <= bC {
		goto bS
	}
	if bC != 0 {
		goto bT
	}
	aw = float64(4096)
bU:
	if base.F64_gt(aw, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(aw, float64(2.147483648e+09)) == 0 {
		goto G
	}
	fQ = base.I32_trunc_sat_f64_s(aw)
bV:
	ab = fQ
bW:
	if ab < fP {
		ab = ab << 1
		goto bW
	}
	Fn8829(m, aa, ab)
	a = m.M
	np = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	h2 = *(*float64)(unsafe.Add(a, uint32(aa)))
	h3 = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(h3, float64(0)) != 0 {
		goto H
	}
	lo = 0
	lp = *(*int32)(unsafe.Add(a, _consts[64]))
	fR = lp << 3
	if fR == lo {
		goto H
	}
	fS = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, fS+base.I32_trunc_sat_f64_u(h2), fS+base.I32_trunc_sat_f64_u(h3), fR)
H:
	*(*int64)(unsafe.Add(a, _consts[67])) = np
	lq = 0
	*(*float64)(unsafe.Add(a, _consts[66])) = h2
	*(*int32)(unsafe.Add(a, _consts[65])) = ab
bS:
	io = 0
	*(*int64)(unsafe.Add(a, uint32(fO)+8)) = io
	*(*int64)(unsafe.Add(a, uint32(fO))) = io
	m.G0 = aa + 16
	lr = 0
	ls = *(*int32)(unsafe.Add(a, _consts[64]))
	mP = *(*float64)(unsafe.Add(a, _consts[66]))
	fT = ls<<3 + base.I32_trunc_sat_f64_u(mP)
	fU = 2147483647
	if uint32(fT) < uint32(fU) {
		goto bX
	}
	fV = fU
bY:
	*(*int64)(unsafe.Add(a, uint32(d+fV))) = 280371170180863
	lt = 0
	lu = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = lu + 1
	if l0 != 83 {
		e = 10
		goto a
	}
	fW = 10 + b
	lv = 0
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	mQ = *(*float64)(unsafe.Add(a, _consts[66]))
	bE = base.I32_trunc_sat_f64_u(mQ)
	fX = bD + bE
	p = b + 1
bZ:
	bF = p << 3
	fY = fX + bF
	lw = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if p <= b {
		bG = bF
		goto I
	}
	ac = bF
	f0 = p + -1
b0:
	f1 = fX + ac
	f2 = *(*int32)(unsafe.Add(a, uint32(f1+-8)))
	if f2 <= fZ {
		bG = ac
		goto I
	}
	f3 = bE + ac
	f4 = 2147483647
	if uint32(f3) < uint32(f4) {
		goto b1
	}
	f5 = f4
b2:
	f6 = bD + f5
	lx = *(*int32)(unsafe.Add(a, uint32(f1+-4)))
	*(*int32)(unsafe.Add(a, uint32(f6)+4)) = lx
	*(*int32)(unsafe.Add(a, uint32(f6))) = f2
	f7 = ac + -8
	f8 = f0 + -1
	if b <= f8 {
		ac = f7
		f0 = f8
		goto b0
	}
	bG = f7
I:
	f9 = bG + bE
	ga = 2147483647
	if uint32(f9) < uint32(ga) {
		goto b3
	}
	gb = ga
b4:
	gc = bD + gb
	*(*int32)(unsafe.Add(a, uint32(gc)+4)) = lw
	*(*int32)(unsafe.Add(a, uint32(gc))) = fZ
	gd = p + 1
	if gd < p {
		goto b5
	}
	bH = gd
b6:
	if bH < fW {
		p = bH
		goto bZ
	}
	ly = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	mR = *(*float64)(unsafe.Add(a, _consts[66]))
	aN = base.I32_trunc_sat_f64_u(mR)
	ge = aM + aN
	aO = aM + (aN + b<<3)
	q = b
	gf = b
b7:
	bI = q << 3
	bJ = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	gg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if q <= b {
		goto J
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ge+bI+-4)))
	if gh+1 < gg {
		goto J
	}
	if bJ <= gh {
		ad = q
		goto K
	}
	gi = bI + -8
	lz = *(*int32)(unsafe.Add(a, uint32(ge+gi)))
	gj = gi + aN
	gk = 2147483647
	if uint32(gj) < uint32(gk) {
		goto b8
	}
	gl = gk
b9:
	gm = aM + gl
	*(*int32)(unsafe.Add(a, uint32(gm)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(gm))) = lz
	ad = q
K:
	gs = gf + 1
	if gs < fW {
		aO = aO + 8
		q = ad
		gf = gs
		goto b7
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = ad
	bK = ad - b
	bL = 1114111
	lA = 0
	lB = m.G0
	aP = lB - 16
	m.G0 = aP
	bM = *(*int32)(unsafe.Add(a, _consts[64]))
	if bK < 1 {
		aS = lA
		bQ = bM
		goto L
	}
	lC = 0
	gt = *(*int32)(unsafe.Add(a, _consts[1]))
	mS = *(*float64)(unsafe.Add(a, _consts[66]))
	aQ = gt + b<<3
	bN = b + 1
	bO = lC
	gu = bM
	b0 = mS
ca:
	gv = base.I32_trunc_sat_f64_u(b0)
	gw = *(*int32)(unsafe.Add(a, uint32(aQ+gv)))
	if gw <= bO {
		aR = gu
		h5 = b0
		gD = gv
		goto cb
	}
	Fn8835(m, aP, 1)
	a = m.M
	lD = 0
	lE = *(*int32)(unsafe.Add(a, _consts[64]))
	h4 = *(*float64)(unsafe.Add(a, _consts[66]))
	gx = base.I32_trunc_sat_f64_u(h4)
	gy = lE<<3 + gx
	gz = 2147483647
	if uint32(gy) < uint32(gz) {
		goto cc
	}
	gA = gz
cd:
	gB = gt + gA
	*(*int32)(unsafe.Add(a, uint32(gB)+4)) = gw + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = bO
	lF = 0
	lG = *(*int32)(unsafe.Add(a, _consts[64]))
	gC = lG + 1
	*(*int32)(unsafe.Add(a, _consts[64])) = gC
	aR = gC
	h5 = h4
	gD = gx
cb:
	gE = *(*int32)(unsafe.Add(a, uint32(aQ+gD+4)))
	bP = gE + 1
	if bL <= gE {
		aS = bP
		bQ = aR
		goto L
	}
	if bN < bK+b {
		aQ = aQ + 8
		bN = bN + 1
		bO = bP
		gu = aR
		b0 = h5
		goto ca
	}
	aS = bP
	bQ = aR
L:
	if bL < aS {
		gK = bQ
		goto ce
	}
	Fn8835(m, aP, 1)
	a = m.M
	lH = 0
	lI = *(*int32)(unsafe.Add(a, _consts[1]))
	lJ = *(*int32)(unsafe.Add(a, _consts[64]))
	mT = *(*float64)(unsafe.Add(a, _consts[66]))
	gF = lJ<<3 + base.I32_trunc_sat_f64_u(mT)
	gG = 2147483647
	if uint32(gF) < uint32(gG) {
		goto cf
	}
	gH = gG
cg:
	gI = lI + gH
	*(*int32)(unsafe.Add(a, uint32(gI)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(gI))) = aS
	lK = 0
	lL = *(*int32)(unsafe.Add(a, _consts[64]))
	gJ = lL + 1
	*(*int32)(unsafe.Add(a, _consts[64])) = gJ
	gK = gJ
ce:
	m.G0 = aP + 16
	bR = gK - bM
	gL = bR << 3
	if gL == 0 {
		goto ch
	}
	mU = *(*float64)(unsafe.Add(a, _consts[66]))
	gM = d + base.I32_trunc_sat_f64_u(mU)
	gN = 3
	base.MemoryCopy(m, gM+b<<(uint(gN)%32), gM+(bK+b)<<(uint(gN)%32), gL)
ch:
	*(*int32)(unsafe.Add(a, _consts[64])) = bR + b
	e = bR
	goto a
aA:
	cM = c + 144
	i1 = 0
	i2 = m.G0
	u = i2 - 16
	m.G0 = u
	i3 = *(*int32)(unsafe.Add(a, _consts[64]))
	cN = (i3 + 1) << 3
	a7 = *(*int32)(unsafe.Add(a, _consts[65]))
	if cN <= a7 {
		goto ci
	}
	if a7 != 0 {
		goto cj
	}
	ah = float64(4096)
ck:
	if base.F64_gt(ah, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(ah, float64(2.147483648e+09)) == 0 {
		goto M
	}
	cO = base.I32_trunc_sat_f64_s(ah)
cl:
	v = cO
cm:
	if v < cN {
		v = v << 1
		goto cm
	}
	Fn8829(m, u, v)
	a = m.M
	na = *(*int64)(unsafe.Add(a, uint32(u)+8))
	hw = *(*float64)(unsafe.Add(a, uint32(u)))
	hx = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(hx, float64(0)) != 0 {
		goto N
	}
	i5 = 0
	i6 = *(*int32)(unsafe.Add(a, _consts[64]))
	cP = i6 << 3
	if cP == i5 {
		goto N
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, cQ+base.I32_trunc_sat_f64_u(hw), cQ+base.I32_trunc_sat_f64_u(hx), cP)
N:
	*(*int64)(unsafe.Add(a, _consts[67])) = na
	i7 = 0
	*(*float64)(unsafe.Add(a, _consts[66])) = hw
	*(*int32)(unsafe.Add(a, _consts[65])) = v
ci:
	h8 = 0
	*(*int64)(unsafe.Add(a, uint32(cM)+8)) = h8
	*(*int64)(unsafe.Add(a, uint32(cM))) = h8
	m.G0 = u + 16
	i8 = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	i9 = *(*int32)(unsafe.Add(a, _consts[64]))
	mv = *(*float64)(unsafe.Add(a, _consts[66]))
	cR = i9<<3 + base.I32_trunc_sat_f64_u(mv)
	cS = 2147483647
	if uint32(cR) < uint32(cS) {
		goto cn
	}
	cT = cS
co:
	*(*int64)(unsafe.Add(a, uint32(g+cT))) = 244813135920
	ja = 0
	cU = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = cU + 1
	cV = c + 144
	jb = m.G0
	w = jb - 16
	m.G0 = w
	cW = (cU + 2) << 3
	a8 = *(*int32)(unsafe.Add(a, _consts[65]))
	if cW <= a8 {
		goto cp
	}
	if a8 != 0 {
		goto cq
	}
	ai = float64(4096)
cr:
	if base.F64_gt(ai, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(ai, float64(2.147483648e+09)) == 0 {
		goto O
	}
	cX = base.I32_trunc_sat_f64_s(ai)
cs:
	x = cX
ct:
	if x < cW {
		x = x << 1
		goto ct
	}
	Fn8829(m, w, x)
	a = m.M
	nb = *(*int64)(unsafe.Add(a, uint32(w)+8))
	hy = *(*float64)(unsafe.Add(a, uint32(w)))
	hz = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(hz, float64(0)) != 0 {
		goto P
	}
	jd = 0
	je = *(*int32)(unsafe.Add(a, _consts[64]))
	cY = je << 3
	if cY == jd {
		goto P
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, cZ+base.I32_trunc_sat_f64_u(hy), cZ+base.I32_trunc_sat_f64_u(hz), cY)
P:
	*(*int64)(unsafe.Add(a, _consts[67])) = nb
	jf = 0
	*(*float64)(unsafe.Add(a, _consts[66])) = hy
	*(*int32)(unsafe.Add(a, _consts[65])) = x
cp:
	h9 = 0
	*(*int64)(unsafe.Add(a, uint32(cV)+8)) = h9
	*(*int64)(unsafe.Add(a, uint32(cV))) = h9
	m.G0 = w + 16
	jg = 0
	jh = *(*int32)(unsafe.Add(a, _consts[64]))
	mw = *(*float64)(unsafe.Add(a, _consts[66]))
	c0 = jh<<3 + base.I32_trunc_sat_f64_u(mw)
	c1 = 2147483647
	if uint32(c0) < uint32(c1) {
		goto cu
	}
	c2 = c1
cv:
	*(*int64)(unsafe.Add(a, uint32(g+c2))) = 386547056705
	ji = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = c3 + 1
	c4 = c + 144
	jj = m.G0
	y = jj - 16
	m.G0 = y
	c5 = (c3 + 2) << 3
	a9 = *(*int32)(unsafe.Add(a, _consts[65]))
	if c5 <= a9 {
		goto cw
	}
	if a9 != 0 {
		goto cx
	}
	aj = float64(4096)
cy:
	if base.F64_gt(aj, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(aj, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	c6 = base.I32_trunc_sat_f64_s(aj)
cz:
	z = c6
cA:
	if z < c5 {
		z = z << 1
		goto cA
	}
	Fn8829(m, y, z)
	a = m.M
	nc = *(*int64)(unsafe.Add(a, uint32(y)+8))
	hA = *(*float64)(unsafe.Add(a, uint32(y)))
	hB = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(hB, float64(0)) != 0 {
		goto R
	}
	jl = 0
	jm = *(*int32)(unsafe.Add(a, _consts[64]))
	c7 = jm << 3
	if c7 == jl {
		goto R
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, c8+base.I32_trunc_sat_f64_u(hA), c8+base.I32_trunc_sat_f64_u(hB), c7)
R:
	*(*int64)(unsafe.Add(a, _consts[67])) = nc
	jn = 0
	*(*float64)(unsafe.Add(a, _consts[66])) = hA
	*(*int32)(unsafe.Add(a, _consts[65])) = z
cw:
	ia = 0
	*(*int64)(unsafe.Add(a, uint32(c4)+8)) = ia
	*(*int64)(unsafe.Add(a, uint32(c4))) = ia
	m.G0 = y + 16
	jo = 0
	jp = *(*int32)(unsafe.Add(a, _consts[64]))
	mx = *(*float64)(unsafe.Add(a, _consts[66]))
	c9 = jp<<3 + base.I32_trunc_sat_f64_u(mx)
	da = 2147483647
	if uint32(c9) < uint32(da) {
		goto cB
	}
	db = da
cC:
	*(*int64)(unsafe.Add(a, uint32(g+db))) = 408021893215
	jq = 0
	dc = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = dc + 1
	dd = c + 144
	jr = m.G0
	A = jr - 16
	m.G0 = A
	de = (dc + 2) << 3
	ba = *(*int32)(unsafe.Add(a, _consts[65]))
	if de <= ba {
		goto cD
	}
	if ba != 0 {
		goto cE
	}
	ak = float64(4096)
cF:
	if base.F64_gt(ak, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(ak, float64(2.147483648e+09)) == 0 {
		goto S
	}
	df = base.I32_trunc_sat_f64_s(ak)
cG:
	B = df
cH:
	if B < de {
		B = B << 1
		goto cH
	}
	Fn8829(m, A, B)
	a = m.M
	nd = *(*int64)(unsafe.Add(a, uint32(A)+8))
	hC = *(*float64)(unsafe.Add(a, uint32(A)))
	hD = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(hD, float64(0)) != 0 {
		goto T
	}
	jt = 0
	ju = *(*int32)(unsafe.Add(a, _consts[64]))
	dg = ju << 3
	if dg == jt {
		goto T
	}
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, dh+base.I32_trunc_sat_f64_u(hC), dh+base.I32_trunc_sat_f64_u(hD), dg)
T:
	*(*int64)(unsafe.Add(a, _consts[67])) = nd
	jv = 0
	*(*float64)(unsafe.Add(a, _consts[66])) = hC
	*(*int32)(unsafe.Add(a, _consts[65])) = B
cD:
	ib = 0
	*(*int64)(unsafe.Add(a, uint32(dd)+8)) = ib
	*(*int64)(unsafe.Add(a, uint32(dd))) = ib
	m.G0 = A + 16
	jw = 0
	jx = *(*int32)(unsafe.Add(a, _consts[64]))
	my = *(*float64)(unsafe.Add(a, _consts[66]))
	di = jx<<3 + base.I32_trunc_sat_f64_u(my)
	dj = 2147483647
	if uint32(di) < uint32(dj) {
		goto cI
	}
	dk = dj
cJ:
	*(*int64)(unsafe.Add(a, uint32(g+dk))) = 523986010209
	jy = 0
	jz = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = jz + 1
	dl = 4
	dm = *(*int32)(unsafe.Add(a, _consts[68]))
	if dm&144 == jy {
		l = dl
		goto U
	}
	if dm&2 == 0 {
		l = dl
		goto U
	}
	dn = c + 144
	jA = 0
	jB = m.G0
	C = jB - 16
	m.G0 = C
	jC = *(*int32)(unsafe.Add(a, _consts[64]))
	do = (jC + 1) << 3
	bb = *(*int32)(unsafe.Add(a, _consts[65]))
	if do <= bb {
		goto cK
	}
	if bb != 0 {
		goto cL
	}
	al = float64(4096)
cM:
	if base.F64_gt(al, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(al, float64(2.147483648e+09)) == 0 {
		goto V
	}
	dp = base.I32_trunc_sat_f64_s(al)
cN:
	D = dp
cO:
	if D < do {
		D = D << 1
		goto cO
	}
	Fn8829(m, C, D)
	a = m.M
	ne = *(*int64)(unsafe.Add(a, uint32(C)+8))
	hE = *(*float64)(unsafe.Add(a, uint32(C)))
	hF = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(hF, float64(0)) != 0 {
		goto W
	}
	jE = 0
	jF = *(*int32)(unsafe.Add(a, _consts[64]))
	dq = jF << 3
	if dq == jE {
		goto W
	}
	dr = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, dr+base.I32_trunc_sat_f64_u(hE), dr+base.I32_trunc_sat_f64_u(hF), dq)
W:
	*(*int64)(unsafe.Add(a, _consts[67])) = ne
	jG = 0
	*(*float64)(unsafe.Add(a, _consts[66])) = hE
	*(*int32)(unsafe.Add(a, _consts[65])) = D
cK:
	ic = 0
	*(*int64)(unsafe.Add(a, uint32(dn)+8)) = ic
	*(*int64)(unsafe.Add(a, uint32(dn))) = ic
	m.G0 = C + 16
	jH = 0
	jI = *(*int32)(unsafe.Add(a, _consts[64]))
	mz = *(*float64)(unsafe.Add(a, _consts[66]))
	ds = jI<<3 + base.I32_trunc_sat_f64_u(mz)
	dt = 2147483647
	if uint32(ds) < uint32(dt) {
		goto cP
	}
	du = dt
cQ:
	*(*int64)(unsafe.Add(a, uint32(g+du))) = 1644972474751
	jJ = 0
	dv = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = dv + 1
	dw = c + 144
	jK = m.G0
	E = jK - 16
	m.G0 = E
	dx = (dv + 2) << 3
	bc = *(*int32)(unsafe.Add(a, _consts[65]))
	if dx <= bc {
		goto cR
	}
	if bc != 0 {
		goto cS
	}
	am = float64(4096)
cT:
	if base.F64_gt(am, float64(-2.147483649e+09)) == 0 {
		goto X
	}
	if base.F64_lt(am, float64(2.147483648e+09)) == 0 {
		goto X
	}
	dy = base.I32_trunc_sat_f64_s(am)
cU:
	F = dy
cV:
	if F < dx {
		F = F << 1
		goto cV
	}
	Fn8829(m, E, F)
	a = m.M
	nf = *(*int64)(unsafe.Add(a, uint32(E)+8))
	hG = *(*float64)(unsafe.Add(a, uint32(E)))
	hH = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(hH, float64(0)) != 0 {
		goto Y
	}
	jM = 0
	jN = *(*int32)(unsafe.Add(a, _consts[64]))
	dz = jN << 3
	if dz == jM {
		goto Y
	}
	dA = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, dA+base.I32_trunc_sat_f64_u(hG), dA+base.I32_trunc_sat_f64_u(hH), dz)
Y:
	*(*int64)(unsafe.Add(a, _consts[67])) = nf
	jO = 0
	*(*float64)(unsafe.Add(a, _consts[66])) = hG
	*(*int32)(unsafe.Add(a, _consts[65])) = F
cR:
	id = 0
	*(*int64)(unsafe.Add(a, uint32(dw)+8)) = id
	*(*int64)(unsafe.Add(a, uint32(dw))) = id
	m.G0 = E + 16
	jP = 0
	jQ = *(*int32)(unsafe.Add(a, _consts[64]))
	mA = *(*float64)(unsafe.Add(a, _consts[66]))
	dB = jQ<<3 + base.I32_trunc_sat_f64_u(mA)
	dC = 2147483647
	if uint32(dB) < uint32(dC) {
		goto cW
	}
	dD = dC
cX:
	*(*int64)(unsafe.Add(a, uint32(g+dD))) = 36464272351530
	jR = 0
	jS = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = jS + 1
	l = 6
U:
	if l0 != 87 {
		e = l
		goto a
	}
	dE = l + b
	if l < 2 {
		goto cY
	}
	jT = 0
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	mB = *(*float64)(unsafe.Add(a, _consts[66]))
	be = base.I32_trunc_sat_f64_u(mB)
	dF = bd + be
	n = b + 1
cZ:
	bf = n << 3
	dG = dF + bf
	jU = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	if n <= b {
		bg = bf
		goto Z
	}
	G = bf
	dI = n + -1
c0:
	dJ = dF + G
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+-8)))
	if dK <= dH {
		bg = G
		goto Z
	}
	dL = be + G
	dM = 2147483647
	if uint32(dL) < uint32(dM) {
		goto c1
	}
	dN = dM
c2:
	dO = bd + dN
	jV = *(*int32)(unsafe.Add(a, uint32(dJ+-4)))
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = jV
	*(*int32)(unsafe.Add(a, uint32(dO))) = dK
	dP = G + -8
	dQ = dI + -1
	if b <= dQ {
		G = dP
		dI = dQ
		goto c0
	}
	bg = dP
Z:
	dR = bg + be
	dS = 2147483647
	if uint32(dR) < uint32(dS) {
		goto c3
	}
	dT = dS
c4:
	dU = bd + dT
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = jU
	*(*int32)(unsafe.Add(a, uint32(dU))) = dH
	dV = n + 1
	if dV < n {
		goto c5
	}
	bh = dV
c6:
	if bh < dE {
		n = bh
		goto cZ
	}
cY:
	if l < 1 {
		bk = b
		goto c7
	}
	jW = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	mC = *(*float64)(unsafe.Add(a, _consts[66]))
	aF = base.I32_trunc_sat_f64_u(mC)
	dW = aE + aF
	aG = aE + (aF + b<<3)
	o = b
	dX = b
c8:
	bi = o << 3
	bj = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	dY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if o <= b {
		goto aa
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(dW+bi+-4)))
	if dZ+1 < dY {
		goto aa
	}
	if bj <= dZ {
		aH = o
		goto ab
	}
	d0 = bi + -8
	jX = *(*int32)(unsafe.Add(a, uint32(dW+d0)))
	d1 = d0 + aF
	d2 = 2147483647
	if uint32(d1) < uint32(d2) {
		goto c9
	}
	d3 = d2
da:
	d4 = aE + d3
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(d4))) = jX
	aH = o
ab:
	d9 = dX + 1
	if d9 < dE {
		aG = aG + 8
		o = aH
		dX = d9
		goto c8
	}
	bk = aH
c7:
	*(*int32)(unsafe.Add(a, _consts[64])) = bk
	bl = bk - b
	bm = 1114111
	jY = 0
	jZ = m.G0
	aI = jZ - 16
	m.G0 = aI
	bn = *(*int32)(unsafe.Add(a, _consts[64]))
	if bl < 1 {
		aL = jY
		br = bn
		goto ac
	}
	j0 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[1]))
	mD = *(*float64)(unsafe.Add(a, _consts[66]))
	aJ = ea + b<<3
	bo = b + 1
	bp = j0
	eb = bn
	bZ = mD
db:
	ec = base.I32_trunc_sat_f64_u(bZ)
	ed = *(*int32)(unsafe.Add(a, uint32(aJ+ec)))
	if ed <= bp {
		aK = eb
		hJ = bZ
		ek = ec
		goto dc
	}
	Fn8835(m, aI, 1)
	a = m.M
	j1 = 0
	j2 = *(*int32)(unsafe.Add(a, _consts[64]))
	hI = *(*float64)(unsafe.Add(a, _consts[66]))
	ee = base.I32_trunc_sat_f64_u(hI)
	ef = j2<<3 + ee
	eg = 2147483647
	if uint32(ef) < uint32(eg) {
		goto dd
	}
	eh = eg
de:
	ei = ea + eh
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = bp
	j3 = 0
	j4 = *(*int32)(unsafe.Add(a, _consts[64]))
	ej = j4 + 1
	*(*int32)(unsafe.Add(a, _consts[64])) = ej
	aK = ej
	hJ = hI
	ek = ee
dc:
	el = *(*int32)(unsafe.Add(a, uint32(aJ+ek+4)))
	bq = el + 1
	if bm <= el {
		aL = bq
		br = aK
		goto ac
	}
	if bo < bl+b {
		aJ = aJ + 8
		bo = bo + 1
		bp = bq
		eb = aK
		bZ = hJ
		goto db
	}
	aL = bq
	br = aK
ac:
	if bm < aL {
		er = br
		goto df
	}
	Fn8835(m, aI, 1)
	a = m.M
	j5 = 0
	j6 = *(*int32)(unsafe.Add(a, _consts[1]))
	j7 = *(*int32)(unsafe.Add(a, _consts[64]))
	mE = *(*float64)(unsafe.Add(a, _consts[66]))
	em = j7<<3 + base.I32_trunc_sat_f64_u(mE)
	en = 2147483647
	if uint32(em) < uint32(en) {
		goto dg
	}
	eo = en
dh:
	ep = j6 + eo
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(ep))) = aL
	j8 = 0
	j9 = *(*int32)(unsafe.Add(a, _consts[64]))
	eq = j9 + 1
	*(*int32)(unsafe.Add(a, _consts[64])) = eq
	er = eq
df:
	m.G0 = aI + 16
	bs = er - bn
	es = bs << 3
	if es == 0 {
		goto di
	}
	mF = *(*float64)(unsafe.Add(a, _consts[66]))
	et = g + base.I32_trunc_sat_f64_u(mF)
	eu = 3
	base.MemoryCopy(m, et+b<<(uint(eu)%32), et+(bl+b)<<(uint(eu)%32), es)
di:
	*(*int32)(unsafe.Add(a, _consts[64])) = bs + b
	e = bs
	goto a
M:
	i4 = Fn10005(m, ah)
	a = m.M
	cO = i4
	goto cl
cj:
	ah = base.F64_convert_i32_s(a7)
	goto ck
cn:
	cT = cR
	goto co
O:
	jc = Fn10005(m, ai)
	a = m.M
	cX = jc
	goto cs
cq:
	ai = base.F64_convert_i32_s(a8)
	goto cr
cu:
	c2 = c0
	goto cv
Q:
	jk = Fn10005(m, aj)
	a = m.M
	c6 = jk
	goto cz
cx:
	aj = base.F64_convert_i32_s(a9)
	goto cy
cB:
	db = c9
	goto cC
S:
	js = Fn10005(m, ak)
	a = m.M
	df = js
	goto cG
cE:
	ak = base.F64_convert_i32_s(ba)
	goto cF
cI:
	dk = di
	goto cJ
V:
	jD = Fn10005(m, al)
	a = m.M
	dp = jD
	goto cN
cL:
	al = base.F64_convert_i32_s(bb)
	goto cM
cP:
	du = ds
	goto cQ
X:
	jL = Fn10005(m, am)
	a = m.M
	dy = jL
	goto cU
cS:
	am = base.F64_convert_i32_s(bc)
	goto cT
cW:
	dD = dB
	goto cX
c1:
	dN = dL
	goto c2
c3:
	dT = dR
	goto c4
c5:
	bh = 2147483647
	goto c6
aa:
	d5 = bi + aF
	d6 = 2147483647
	if uint32(d5) < uint32(d6) {
		goto dj
	}
	d7 = d6
dk:
	d8 = aE + d7
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(d8))) = dY
	aH = o + 1
	goto ab
c9:
	d3 = d1
	goto da
dj:
	d7 = d5
	goto dk
dd:
	eh = ef
	goto de
dg:
	eo = em
	goto dh
o:
	kd = Fn10005(m, an)
	a = m.M
	ex = kd
	goto aU
aS:
	an = base.F64_convert_i32_s(bt)
	goto aT
aW:
	eC = eA
	goto aX
q:
	kl = Fn10005(m, ao)
	a = m.M
	eG = kl
	goto a1
aZ:
	ao = base.F64_convert_i32_s(bu)
	goto a0
a3:
	eL = eJ
	goto a4
s:
	kt = Fn10005(m, ap)
	a = m.M
	eP = kt
	goto a8
a6:
	ap = base.F64_convert_i32_s(bv)
	goto a7
ba:
	eU = eS
	goto bb
u:
	kB = Fn10005(m, aq)
	a = m.M
	eY = kB
	goto bf
bd:
	aq = base.F64_convert_i32_s(bw)
	goto be
bh:
	e3 = e1
	goto bi
w:
	kJ = Fn10005(m, ar)
	a = m.M
	e7 = kJ
	goto bm
bk:
	ar = base.F64_convert_i32_s(bx)
	goto bl
bo:
	fc = fa
	goto bp
y:
	kR = Fn10005(m, as)
	a = m.M
	fg = kR
	goto bt
br:
	as = base.F64_convert_i32_s(by)
	goto bs
bv:
	fl = fj
	goto bw
A:
	kZ = Fn10005(m, at)
	a = m.M
	fp = kZ
	goto bA
by:
	at = base.F64_convert_i32_s(bz)
	goto bz
bC:
	fu = fs
	goto bD
C:
	k7 = Fn10005(m, au)
	a = m.M
	fy = k7
	goto bH
bF:
	au = base.F64_convert_i32_s(bA)
	goto bG
bJ:
	fD = fB
	goto bK
E:
	lf = Fn10005(m, av)
	a = m.M
	fH = lf
	goto bO
bM:
	av = base.F64_convert_i32_s(bB)
	goto bN
bQ:
	fM = fK
	goto bR
G:
	ln = Fn10005(m, aw)
	a = m.M
	fQ = ln
	goto bV
bT:
	aw = base.F64_convert_i32_s(bC)
	goto bU
bX:
	fV = fT
	goto bY
b1:
	f5 = f3
	goto b2
b3:
	gb = f9
	goto b4
b5:
	bH = 2147483647
	goto b6
J:
	gn = bI + aN
	gp = 2147483647
	if uint32(gn) < uint32(gp) {
		goto dl
	}
	gq = gp
dm:
	gr = aM + gq
	*(*int32)(unsafe.Add(a, uint32(gr)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(gr))) = gg
	ad = q + 1
	goto K
b8:
	gl = gj
	goto b9
dl:
	gq = gn
	goto dm
cc:
	gA = gy
	goto cd
cf:
	gH = gF
	goto cg
k:
	gQ = gP
	goto aC
aB:
	lU = 0
	lV = *(*int32)(unsafe.Add(a, _consts[1]))
	mX = *(*float64)(unsafe.Add(a, _consts[72]))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(lV+base.I32_trunc_sat_f64_u(mX)+ae)+4)))
	gP = lW
	goto k
c:
	return 0
l:
	gT = gS
	goto aE
aD:
	l5 = 0
	l6 = *(*int32)(unsafe.Add(a, _consts[1]))
	m0 = *(*float64)(unsafe.Add(a, _consts[72]))
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(l6+base.I32_trunc_sat_f64_u(m0)+af)+4)))
	gS = l7
	goto l
ad:
	j = 1
	goto b
ae:
	l9 = 0
	ma = *(*int32)(unsafe.Add(a, _consts[1]))
	mb = *(*int32)(unsafe.Add(a, uint32(ma+g1)))
	j = base.B2i32(mb == l9)
	goto b
m:
	bS = 0
	if gY != 1 {
		j = bS
		goto b
	}
	if gX&-129 != 67 {
		j = bS
		goto b
	}
	m5 = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_ne(m5, float64(0)) != 0 {
		j = bS
		goto b
	}
	m6 = *(*float64)(unsafe.Add(a, uint32(i)))
	g0 = base.I32_trunc_sat_f64_u(m6)
	if g0 == 0 {
		goto ad
	}
	g1 = g0
	goto ae
aH:
	m4 = *(*float64)(unsafe.Add(a, uint32(h)))
	gZ = base.I32_trunc_sat_f64_u(m4)
	if gZ != 0 {
		g1 = gZ
		goto ae
	}
	goto ad
n:
	Fn8835(m, aT, 1)
	a = m.M
	mj = 0
	mk = *(*int32)(unsafe.Add(a, _consts[64]))
	m8 = *(*float64)(unsafe.Add(a, _consts[66]))
	hh = base.I32_trunc_sat_f64_u(m8)
	hi = mk<<3 + hh
	hj = 2147483647
	if uint32(hi) < uint32(hj) {
		goto dn
	}
	hk = hj
do:
	hl = aU + hk
	*(*int32)(unsafe.Add(a, uint32(hl)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(hl))) = hg
	ml = 0
	mm = *(*int32)(unsafe.Add(a, _consts[64]))
	hm = mm + 1
	*(*int32)(unsafe.Add(a, _consts[64])) = hm
	hn = hh
	ho = hm
	goto aN
aK:
	hb = g9
	goto aL
dn:
	hk = hi
	goto do
}
func Fn17966(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var dW, b, bq, br, bs, bt, bu, bv, u, ap, bw, v, aq, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, R, bI, bJ, w, bK, bL int32
	var bM, x, y, h, bN, S, bO, o, bP, bQ, bR, bS, ar, as, dX, dY int64
	var at, au, bT, bU, av, aw, dZ, d0, bV, z, e, p, ax, i, bW, d int64
	var bX, A, B, bY, bZ, T, b0, b1, b2, b3, b4, ay, d1, az, C, b5 int64
	var b6, U, b7, b8, b9, ca, cb, d2, d3, D, cc, E, cd, ce, V, cf int64
	var cg, ch, ci, cj, aA, d4, aB, F, ck, cl, W, cm, cn, co, cp, cq int64
	var d5, d6, G, cr, H, cs, ct, X, cu, cv, cw, cx, cy, aC, d7, aD int64
	var I, cz, cA, Y, cB, cC, cD, cE, cF, d8, d9, J, cG, K, cH, cI int64
	var Z, cJ, cK, cL, cM, cN, aE, ea, aF, L, cO, cP, aa, cQ, cR, cS int64
	var cT, cU, eb, ec, N, cV, O, cW, cX, ab, cY, cZ, c0, c1, c2, aG int64
	var ed, aH, P, c3, c4, ac, c5, c6, c7, c8, c9, da, db, c, ad, aI int64
	var ee, ef, dc, dd, j, de, df, dg, q, k, dh, aJ, di, dj, aK, aL int64
	var dk, dl, aM, aN, dm, aO, dn, do, dp, dq, dr, aP, ds, dt, aQ, aR int64
	var du, dv, aS, aT, dw, aU, aV, dx, ae, dy, af, dz, ag, aW, ah, ai int64
	var aX, aY, dA, aZ, a0, a1, a2, dB, a3, a4, dC, a5, a6, a7, a8, dD int64
	var dE, a9, Q, l, n, ba, aj, bb, dF, bc, bd, be, dG, bf, dH, dI int64
	var ak, r, bg, al, bh, dJ, bi, bj, bk, dK, bl, bm, dL, s, t, am int64
	var an, dM, dN, dO, dP, dQ, dR, bn, ao, dS, bo, bp, eg, eh, dT, dU int64
	var dV, f, g int64
	dW = m.G0
	b = dW - 208
	m.G0 = b
	bM = 281474976710655
	x = l4 & bM
	y = l2 & bM
	h = (l4 ^ l2) & int64(-9223372036854775807-1)
	bN = 48
	bq = 32767
	br = base.I32_wrap_i64(int64(uint64(l4)>>(uint(bN)%64))) & bq
	bs = base.I32_wrap_i64(int64(uint64(l2)>>(uint(bN)%64))) & bq
	if uint32(bs+-32767) < 4294934530 {
		goto g
	}
	if 4294934530 <= uint32(br+-32767) {
		z = l1
		e = l3
		p = x
		ax = y
		aq = 0
		goto b
	}
g:
	S = l2 & 9223372036854775807
	bO = 9223090561878065152
	if S == bO {
		goto h
	}
	bt = base.B2i32(uint64(S) < uint64(bO))
i:
	if bt != 0 {
		goto j
	}
	f = l1
	g = l2 | 140737488355328
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	m.G0 = b + 208
	return
b:
	bx = b + 160
	i = p | 281474976710656
	bW = i << 15
	d = int64(uint64(e)>>49) | bW
	bX = 0
	A = 8432131806905394308 - d
	B = 32
	bY = int64(uint64(A) >> (uint(B) % 64))
	bZ = int64(uint64(d) >> (uint(B) % 64))
	T = 4294967295
	b0 = A & T
	b1 = d & T
	b2 = b0 * b1
	b3 = int64(uint64(b2)>>(uint(B)%64)) + b0*bZ
	b4 = b3&T + bY*b1
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = bX*d + bX*A + bY*bZ + int64(uint64(b3)>>(uint(B)%64)) + int64(uint64(b4)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(bx))) = b4<<(uint(B)%64) | b2&T
	by = b + 144
	ay = 0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	az = ay - d1
	C = 32
	b5 = int64(uint64(A) >> (uint(C) % 64))
	b6 = int64(uint64(az) >> (uint(C) % 64))
	U = 4294967295
	b7 = A & U
	b8 = az & U
	b9 = b7 * b8
	ca = int64(uint64(b9)>>(uint(C)%64)) + b7*b6
	cb = ca&U + b5*b8
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = ay*az + ay*A + b5*b6 + int64(uint64(ca)>>(uint(C)%64)) + int64(uint64(cb)>>(uint(C)%64))
	*(*int64)(unsafe.Add(a, uint32(by))) = cb<<(uint(C)%64) | b9&U
	bz = b + 128
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	D = int64(uint64(d2)>>63) | d3<<1
	cc = 0
	E = 32
	cd = int64(uint64(d) >> (uint(E) % 64))
	ce = int64(uint64(D) >> (uint(E) % 64))
	V = 4294967295
	cf = d & V
	cg = D & V
	ch = cf * cg
	ci = int64(uint64(ch)>>(uint(E)%64)) + cf*ce
	cj = ci&V + cd*cg
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = cc*D + cc*d + cd*ce + int64(uint64(ci)>>(uint(E)%64)) + int64(uint64(cj)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(bz))) = cj<<(uint(E)%64) | ch&V
	bA = b + 112
	aA = 0
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	aB = aA - d4
	F = 32
	ck = int64(uint64(aB) >> (uint(F) % 64))
	cl = int64(uint64(D) >> (uint(F) % 64))
	W = 4294967295
	cm = aB & W
	cn = D & W
	co = cm * cn
	cp = int64(uint64(co)>>(uint(F)%64)) + cm*cl
	cq = cp&W + ck*cn
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = aA*D + aA*aB + ck*cl + int64(uint64(cp)>>(uint(F)%64)) + int64(uint64(cq)>>(uint(F)%64))
	*(*int64)(unsafe.Add(a, uint32(bA))) = cq<<(uint(F)%64) | co&W
	bB = b + 96
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	G = int64(uint64(d5)>>63) | d6<<1
	cr = 0
	H = 32
	cs = int64(uint64(d) >> (uint(H) % 64))
	ct = int64(uint64(G) >> (uint(H) % 64))
	X = 4294967295
	cu = d & X
	cv = G & X
	cw = cu * cv
	cx = int64(uint64(cw)>>(uint(H)%64)) + cu*ct
	cy = cx&X + cs*cv
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = cr*G + cr*d + cs*ct + int64(uint64(cx)>>(uint(H)%64)) + int64(uint64(cy)>>(uint(H)%64))
	*(*int64)(unsafe.Add(a, uint32(bB))) = cy<<(uint(H)%64) | cw&X
	bC = b + 80
	aC = 0
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aD = aC - d7
	I = 32
	cz = int64(uint64(aD) >> (uint(I) % 64))
	cA = int64(uint64(G) >> (uint(I) % 64))
	Y = 4294967295
	cB = aD & Y
	cC = G & Y
	cD = cB * cC
	cE = int64(uint64(cD)>>(uint(I)%64)) + cB*cA
	cF = cE&Y + cz*cC
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = aC*G + aC*aD + cz*cA + int64(uint64(cE)>>(uint(I)%64)) + int64(uint64(cF)>>(uint(I)%64))
	*(*int64)(unsafe.Add(a, uint32(bC))) = cF<<(uint(I)%64) | cD&Y
	bD = b + 64
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	J = int64(uint64(d8)>>63) | d9<<1
	cG = 0
	K = 32
	cH = int64(uint64(d) >> (uint(K) % 64))
	cI = int64(uint64(J) >> (uint(K) % 64))
	Z = 4294967295
	cJ = d & Z
	cK = J & Z
	cL = cJ * cK
	cM = int64(uint64(cL)>>(uint(K)%64)) + cJ*cI
	cN = cM&Z + cH*cK
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = cG*J + cG*d + cH*cI + int64(uint64(cM)>>(uint(K)%64)) + int64(uint64(cN)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(bD))) = cN<<(uint(K)%64) | cL&Z
	bE = b + 48
	aE = 0
	ea = *(*int64)(unsafe.Add(a, uint32(b)+72))
	aF = aE - ea
	L = 32
	cO = int64(uint64(aF) >> (uint(L) % 64))
	cP = int64(uint64(J) >> (uint(L) % 64))
	aa = 4294967295
	cQ = aF & aa
	cR = J & aa
	cS = cQ * cR
	cT = int64(uint64(cS)>>(uint(L)%64)) + cQ*cP
	cU = cT&aa + cO*cR
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = aE*J + aE*aF + cO*cP + int64(uint64(cT)>>(uint(L)%64)) + int64(uint64(cU)>>(uint(L)%64))
	*(*int64)(unsafe.Add(a, uint32(bE))) = cU<<(uint(L)%64) | cS&aa
	bF = b + 32
	eb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ec = *(*int64)(unsafe.Add(a, uint32(b)+56))
	N = int64(uint64(eb)>>63) | ec<<1
	cV = 0
	O = 32
	cW = int64(uint64(d) >> (uint(O) % 64))
	cX = int64(uint64(N) >> (uint(O) % 64))
	ab = 4294967295
	cY = d & ab
	cZ = N & ab
	c0 = cY * cZ
	c1 = int64(uint64(c0)>>(uint(O)%64)) + cY*cX
	c2 = c1&ab + cW*cZ
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = cV*N + cV*d + cW*cX + int64(uint64(c1)>>(uint(O)%64)) + int64(uint64(c2)>>(uint(O)%64))
	*(*int64)(unsafe.Add(a, uint32(bF))) = c2<<(uint(O)%64) | c0&ab
	bG = b + 16
	aG = 0
	ed = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aH = aG - ed
	P = 32
	c3 = int64(uint64(aH) >> (uint(P) % 64))
	c4 = int64(uint64(N) >> (uint(P) % 64))
	ac = 4294967295
	c5 = aH & ac
	c6 = N & ac
	c7 = c5 * c6
	c8 = int64(uint64(c7)>>(uint(P)%64)) + c5*c4
	c9 = c8&ac + c3*c6
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = aG*N + aG*aH + c3*c4 + int64(uint64(c8)>>(uint(P)%64)) + int64(uint64(c9)>>(uint(P)%64))
	*(*int64)(unsafe.Add(a, uint32(bG))) = c9<<(uint(P)%64) | c7&ac
	bH = aq + (bs - br)
	da = 2
	db = z << (uint(da) % 64)
	c = 32
	ad = int64(uint64(db) >> (uint(c) % 64))
	aI = 0
	ee = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ef = *(*int64)(unsafe.Add(a, uint32(b)+24))
	dc = -1
	dd = int64(uint64(ee)>>63) | ef<<1 + dc
	j = int64(uint64(dd) >> (uint(c) % 64))
	de = e << 15
	df = int64(uint64(de) >> (uint(c) % 64))
	dg = j * df
	q = 4294967295
	k = dd & q
	dh = d & q
	aJ = dg + k*dh
	di = de & 4294934528
	dj = j * di
	aK = dj + k*df
	aL = aJ + (int64(uint64(aK)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aK) < uint64(dj)))<<(uint(c)%64))
	dk = j * dh
	dl = int64(uint64(bW) >> (uint(c) % 64))
	aM = dk + k*dl
	aN = aL + aM<<(uint(c)%64)
	dm = aK << (uint(c) % 64)
	aO = aN + base.I64_extend_i32_u(base.B2i32(uint64(dm+k*di) < uint64(dm)))
	dn = aI - aO
	do = int64(uint64(dn) >> (uint(c) % 64))
	dp = do * j
	dq = aI - (int64(uint64(aM)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aM) < uint64(dk)))<<(uint(c)%64) + j*dl + (base.I64_extend_i32_u(base.B2i32(uint64(aJ) < uint64(dg))) + base.I64_extend_i32_u(base.B2i32(uint64(aL) < uint64(aJ))) + base.I64_extend_i32_u(base.B2i32(uint64(aN) < uint64(aL))) + base.I64_extend_i32_u(base.B2i32(uint64(aO) < uint64(aN)))) + base.I64_extend_i32_u(base.B2i32(aO != aI)))
	dr = dq & q
	aP = dp + dr*k
	ds = dn & q
	dt = ds * j
	aQ = dt + do*k
	aR = aP + (int64(uint64(aQ)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aQ) < uint64(dt)))<<(uint(c)%64))
	du = dr * j
	dv = int64(uint64(dq) >> (uint(c) % 64))
	aS = du + dv*k
	aT = aR + aS<<(uint(c)%64)
	dw = aQ << (uint(c) % 64)
	aU = aT + base.I64_extend_i32_u(base.B2i32(uint64(dw+ds*k) < uint64(dw)))
	aV = aU + -2
	dx = base.I64_extend_i32_u(base.B2i32(uint64(aP) < uint64(dp))) + base.I64_extend_i32_u(base.B2i32(uint64(aR) < uint64(aP))) + base.I64_extend_i32_u(base.B2i32(uint64(aT) < uint64(aR))) + (int64(uint64(aS)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(aS) < uint64(du)))<<(uint(c)%64) + dv*j) + base.I64_extend_i32_u(base.B2i32(uint64(aU) < uint64(aT))) + base.I64_extend_i32_u(base.B2i32(uint64(aV) < uint64(aU))) + dc
	ae = int64(uint64(dx) >> (uint(c) % 64))
	dy = ad * ae
	af = int64(uint64(aV) >> (uint(c) % 64))
	dz = ax << (uint(da) % 64)
	ag = int64(uint64(dz)>>(uint(c)%64)) | 262144
	aW = dy + af*ag
	ah = dx & q
	ai = (int64(uint64(z)>>62) | dz) & q
	aX = aW + ah*ai
	aY = aV & q
	dA = aY * ai
	aZ = dA + af*ad
	a0 = db & 4294967292
	a1 = aZ + ah*a0
	a2 = aX + (base.I64_extend_i32_u(base.B2i32(uint64(aZ) < uint64(dA))) + base.I64_extend_i32_u(base.B2i32(uint64(a1) < uint64(aZ))))
	dB = ah * ag
	a3 = dB + ai*ae
	a4 = a2 + a3<<(uint(c)%64)
	dC = aY * ag
	a5 = dC + af*ai
	a6 = a5 + a0*ae
	a7 = a6 + ah*ad
	a8 = a4 + (int64(uint64(a7)>>(uint(c)%64)) | (base.I64_extend_i32_u(base.B2i32(uint64(a5) < uint64(dC)))+base.I64_extend_i32_u(base.B2i32(uint64(a6) < uint64(a5)))+base.I64_extend_i32_u(base.B2i32(uint64(a7) < uint64(a6))))<<(uint(c)%64))
	dD = aY * ad
	dE = dD + af*a0
	a9 = a1 + (int64(uint64(dE)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(dE) < uint64(dD)))<<(uint(c)%64))
	Q = a8 + (base.I64_extend_i32_u(base.B2i32(uint64(a9) < uint64(a1))) + base.I64_extend_i32_u(base.B2i32(uint64(a9+a7<<(uint(c)%64)) < uint64(a9))))
	l = base.I64_extend_i32_u(base.B2i32(uint64(aW) < uint64(dy))) + base.I64_extend_i32_u(base.B2i32(uint64(aX) < uint64(aW))) + ag*ae + base.I64_extend_i32_u(base.B2i32(uint64(a2) < uint64(aX))) + (base.I64_extend_i32_u(base.B2i32(uint64(a3) < uint64(dB)))<<(uint(c)%64) | int64(uint64(a3)>>(uint(c)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(a4) < uint64(a2))) + base.I64_extend_i32_u(base.B2i32(uint64(a8) < uint64(a4))) + base.I64_extend_i32_u(base.B2i32(uint64(Q) < uint64(a8)))
	if 562949953421312 <= uint64(l) {
		goto k
	}
	n = 32
	ba = int64(uint64(Q) >> (uint(n) % 64))
	aj = 4294967295
	bb = e & aj
	dF = ba * bb
	bc = Q & aj
	bd = int64(uint64(e) >> (uint(n) % 64))
	be = dF + bc*bd
	dG = be << (uint(n) % 64)
	bf = dG + bc*bb
	dH = 0
	s = dH - bf
	t = Q
	am = l
	R = bH + -1
	an = z<<49 - (base.I64_extend_i32_u(base.B2i32(uint64(bf) < uint64(dG))) + (int64(uint64(be)>>(uint(n)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(be) < uint64(dF)))<<(uint(n)%64) + (bc*(p&aj) + ba*bd + l&aj*bb)) + (e*int64(uint64(l)>>(uint(n)%64))+Q*int64(uint64(i)>>(uint(n)%64))+ba*p+bd*l)<<(uint(n)%64)) - base.I64_extend_i32_u(base.B2i32(bf != dH))
l:
	if R <= 16383 {
		goto m
	}
	f = 0
	g = h | 9223090561878065152
	goto a
j:
	o = l4 & 9223372036854775807
	bP = 9223090561878065152
	if o == bP {
		goto n
	}
	bu = base.B2i32(uint64(o) < uint64(bP))
o:
	if bu != 0 {
		goto p
	}
	f = l3
	g = l4 | 140737488355328
	goto a
h:
	bt = base.B2i32(l1 == 0)
	goto i
p:
	if l1|(S^9223090561878065152) != 0 {
		goto q
	}
	if base.B2i32(l3|(o^9223090561878065152) == 0) == 0 {
		goto r
	}
	f = 0
	g = 9223231299366420480
	goto a
n:
	bu = base.B2i32(l3 == 0)
	goto o
c:
	f = 0
	g = bV
	goto a
q:
	if l3|(o^9223090561878065152) == 0 {
		bV = h
		goto c
	}
	if l1|S != 0 {
		goto s
	}
	if l3|o == 0 {
		goto t
	}
	bQ = h
u:
	f = 0
	g = bQ
	goto a
r:
	bV = h | 9223090561878065152
	goto c
s:
	if l3|o != 0 {
		goto v
	}
	f = 0
	g = h | 9223090561878065152
	goto a
t:
	bQ = 9223231299366420480
	goto u
v:
	if 281474976710656 <= uint64(S) {
		at = l1
		au = y
		ap = 0
		goto w
	}
	bv = b + 192
	if y != 0 {
		goto x
	}
	bR = base.I64_clz(l1) + 64
y:
	u = (base.I32_wrap_i64(bR) + -15) & 255
	if u <= 63 {
		goto z
	}
	ar = 0
	as = l1 << (uint(base.I64_extend_i32_u(u)) % 64)
d:
	*(*int64)(unsafe.Add(a, uint32(bv))) = ar
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = as
	dX = *(*int64)(unsafe.Add(a, uint32(b)+200))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	at = dY
	au = dX
	ap = 1 - u
w:
	if 281474976710656 <= uint64(o) {
		z = at
		e = l3
		p = x
		ax = au
		aq = ap
		goto b
	}
	bw = b + 176
	if x != 0 {
		goto A
	}
	bT = base.I64_clz(l3) + 64
B:
	v = (base.I32_wrap_i64(bT) + -15) & 255
	if v <= 63 {
		goto C
	}
	av = 0
	aw = l3 << (uint(base.I64_extend_i32_u(v)) % 64)
e:
	*(*int64)(unsafe.Add(a, uint32(bw))) = av
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = aw
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	z = at
	e = d0
	p = dZ
	ax = au
	aq = v + ap + -1
	goto b
x:
	bR = base.I64_clz(y)
	goto y
z:
	if u == 0 {
		ar = l1
		as = y
		goto d
	}
	bS = base.I64_extend_i32_u(u)
	ar = l1 << (uint(bS) % 64)
	as = int64(uint64(l1)>>(uint(base.I64_extend_i32_u(0-u))%64)) | y<<(uint(bS)%64)
	goto d
A:
	bT = base.I64_clz(x)
	goto B
C:
	if v == 0 {
		av = l3
		aw = x
		goto e
	}
	bU = base.I64_extend_i32_u(v)
	av = l3 << (uint(bU) % 64)
	aw = int64(uint64(l3)>>(uint(base.I64_extend_i32_u(0-v))%64)) | x<<(uint(bU)%64)
	goto e
k:
	dI = 1
	ak = int64(uint64(Q)>>(uint(dI)%64)) | l<<63
	r = 32
	bg = int64(uint64(ak) >> (uint(r) % 64))
	al = 4294967295
	bh = e & al
	dJ = bg * bh
	bi = ak & al
	bj = int64(uint64(e) >> (uint(r) % 64))
	bk = dJ + bi*bj
	dK = bk << (uint(r) % 64)
	bl = dK + bi*bh
	bm = int64(uint64(l) >> (uint(dI) % 64))
	dL = 0
	s = dL - bl
	t = ak
	am = bm
	R = bH
	an = z<<48 - (base.I64_extend_i32_u(base.B2i32(uint64(bl) < uint64(dK))) | (ak*int64(uint64(i)>>(uint(r)%64))+e*int64(uint64(l)>>33)+bj*bm+bg*p)<<(uint(r)%64) + (int64(uint64(bk)>>(uint(r)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(bk) < uint64(dJ)))<<(uint(r)%64) + (bm&al*bh + bg*bj + bi*(p&al)))) - base.I64_extend_i32_u(base.B2i32(bl != dL))
	goto l
m:
	bI = R + 16383
	if -16383 < R {
		goto D
	}
	if bI != 0 {
		goto E
	}
	dM = 1
	dN = an<<(uint(dM)%64) | int64(uint64(s)>>63)
	if dN == i {
		goto F
	}
	bJ = base.B2i32(uint64(i) < uint64(dN))
G:
	dO = t + base.I64_extend_i32_u(bJ)
	dP = am&281474976710655 + base.I64_extend_i32_u(base.B2i32(uint64(dO) < uint64(t)))
	if uint64(dP) < 281474976710656 {
		goto H
	}
	f = 0
	g = h | 281474976710656
	goto a
I:
	f = 0
	g = h
	goto a
D:
	dT = 1
	dU = an<<(uint(dT)%64) | int64(uint64(s)>>63)
	if dU == i {
		goto J
	}
	bL = base.B2i32(uint64(i) <= uint64(dU))
K:
	dV = t + base.I64_extend_i32_u(bL)
	f = dV
	g = am&281474976710655 | h + base.I64_extend_i32_u(base.B2i32(uint64(dV) < uint64(t))) + base.I64_extend_i32_u(bI)<<48
	goto a
E:
	w = (2 - R) & 127
	if 112 < uint32(w) {
		goto I
	}
	dQ = 1
	dR = an<<(uint(dQ)%64) | int64(uint64(s)>>63)
	if dR == i {
		goto L
	}
	bK = base.B2i32(uint64(i) < uint64(dR))
M:
	bn = t + base.I64_extend_i32_u(bK)
	ao = am + base.I64_extend_i32_u(base.B2i32(uint64(bn) < uint64(t)))
	if w <= 63 {
		goto N
	}
	bo = int64(uint64(ao) >> (uint(base.I64_extend_i32_u(w)) % 64))
	bp = 0
f:
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	eg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eh = *(*int64)(unsafe.Add(a, uint32(b)))
	f = eh
	g = eg&281474976710655 | h
	goto a
H:
	f = dO
	g = dP | h
	goto a
F:
	bJ = base.B2i32(uint64(e) < uint64(s<<(uint(dM)%64)))
	goto G
L:
	bK = base.B2i32(uint64(e) < uint64(s<<(uint(dQ)%64)))
	goto M
N:
	if w == 0 {
		bo = bn
		bp = ao
		goto f
	}
	dS = base.I64_extend_i32_u(w)
	bo = ao<<(uint(base.I64_extend_i32_u(0-w))%64) | int64(uint64(bn)>>(uint(dS)%64))
	bp = int64(uint64(ao) >> (uint(dS) % 64))
	goto f
J:
	bL = base.B2i32(uint64(e) <= uint64(s<<(uint(dT)%64)))
	goto K
}
