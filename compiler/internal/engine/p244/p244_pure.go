package p244

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p243"
	"unsafe"
)

func Fn747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ai, b, aj, ak, y, c, e, al, f, p, am, z, A, B, an, ao int32
	var ap, C, g, aq, h, q, ar, D, E, F, as, at, au, av, G, i int32
	var aw, j, r, ax, H, I, J, ay, az, aA, aB, K, k, aC, l, s int32
	var aD, L, N, O, aE, aF, aG, P, n, aH, o, t, aI, Q, R, S int32
	var aJ, aK, aL, aM int32
	var d, aN, aO, aP, aQ, T, U, V, W, aR, aS, X, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, u, v, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, Y, Z, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, bq, aa, ab, br, bs, ac, ad, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, bC, w, x, ae, af, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, ag, ah, bL, bM, bN, bO, bP, bQ, bR, bS float64
	ai = m.G0
	b = ai - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aj-(b+576)) < 131073 {
		goto b
	}
	Fn8678(m, b+576)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	d = 0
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN == 7 {
		goto k
	}
	e = y
l:
	if e == 0 {
		f = y
		goto m
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = al
m:
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(p)>>16) != f {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	z = c + am
	A = p & 65535
	B = A << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aO
	bK = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bK
n:
	T = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = V
	W = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	Fn9870(m, b+448, b+384, b+368, b+352)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(X+-1) {
		goto o
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto d
	}
e:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
p:
	m.G0 = b + 2624
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(bJ)
	goto l
c:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aQ
	Fn9162(m, b+464, b+400, 264544, 3396120)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto n
d:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aW
	C = 0
	bL = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX == 7 {
		goto q
	}
	g = C
r:
	if g == 0 {
		h = C
		goto s
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aq
s:
	if h == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[3])))
	if int32(uint32(q)>>16) != h {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	D = c + ar
	E = q & 65535
	F = E << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aY
	bM = *(*float64)(unsafe.Add(a, uint32(D+F+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bM
t:
	u = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a4
	Fn9870(m, b+544, b+304, b+288, b+272)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if au == 0 {
		goto u
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	Fn9166(m, b+528, b+256, 129200, b+240, 3396264, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ba
	G = 0
	bN = *(*float64)(unsafe.Add(a, uint32(l1)))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bb == 7 {
		goto v
	}
	i = G
w:
	if i == 0 {
		j = G
		goto x
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aw
x:
	if j == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[4])))
	if int32(uint32(r)>>16) != j {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	H = c + ax
	I = r & 65535
	J = I << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bc
	bO = *(*float64)(unsafe.Add(a, uint32(H+J+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bO
y:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	Fn9881(m, b+496, b+208, b+192)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if aA == 0 {
		goto z
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bk
	Fn9166(m, b+480, b+176, 124488, b+160, 3396408, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bm
	K = 0
	bP = *(*float64)(unsafe.Add(a, uint32(l1)))
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bn == 7 {
		goto A
	}
	k = K
B:
	if k == 0 {
		l = K
		goto C
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aC
C:
	if l == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[5])))
	if int32(uint32(s)>>16) != l {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	L = c + aD
	N = s & 65535
	O = N << 3
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bo
	bQ = *(*float64)(unsafe.Add(a, uint32(L+O+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bQ
D:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aa
	br = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	Fn10157(m, b+464, b+128, 124488, 3396552)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ad
	bt = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	Fn9870(m, b+464, b+112, b+96, b+80)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = by
	P = 0
	bR = *(*float64)(unsafe.Add(a, uint32(l1)))
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bz == 7 {
		goto E
	}
	n = P
F:
	if n == 0 {
		o = P
		goto G
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aH
G:
	if o == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[6])))
	if int32(uint32(t)>>16) != o {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Q = c + aI
	R = t & 65535
	S = R << 3
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bA
	bS = *(*float64)(unsafe.Add(a, uint32(Q+S+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bS
j:
	w = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = x
	ae = 4681533044337672192
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto p
o:
	if X == 0 {
		goto e
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	ap = Fn10003(m, b+336)
	a = m.M
	if ap == 0 {
		goto e
	}
	goto d
q:
	g = base.I32_trunc_sat_f64_u(bL)
	goto r
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a0
	Fn9162(m, b+464, b+320, 269176, 3396192)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto t
z:
	Fn10017(m, 42, 96824)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	i = base.I32_trunc_sat_f64_u(bN)
	goto w
g:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	Fn9162(m, b+464, b+224, 281120, 3396336)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto y
A:
	k = base.I32_trunc_sat_f64_u(bP)
	goto B
h:
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	Fn9162(m, b+464, b+144, 269504, 3396480)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto D
E:
	n = base.I32_trunc_sat_f64_u(bR)
	goto F
i:
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	Fn9162(m, b+464, b+64, 245008, 3396624)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn1649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var T, a, U, V, W, X, Y, Z, aa, ab, g, h, l, i, n, o int32
	var p, e, ac, ad, ae, q, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at int32
	var c, r, au, av, s, aw, t, ax, ay, j, az, u, aA, aB, v, aC int64
	var aD, f, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, w, x, aW, y, aX, aY, aZ, z, A, B, C, a0 int64
	var a1, D, a2, a3, a4, a5, k, a6, E, F, G, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, H, I, bi, bj, J, bk, bl, K int64
	var bm, bn, bo, bp, L, N, bq, d, O, P, Q, br, R, S float64
	T = m.G0
	a = T - 2688
	m.G0 = a
	if 33030144 <= uint32(a+640) {
		goto f
	}
	U = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(U-(a+640)) < 131073 {
		goto f
	}
	Fn8678(m, a+640)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if r == c {
		goto g
	}
	if r != 7 {
		goto o
	}
	bm = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bm) == 0 {
		goto g
	}
o:
	au = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = au
	av = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = av
	Fn10157(m, a+608, a+416, 97064, 3077592)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = s
	aw = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aw
	t = s & 4294967295
	if t != 72 {
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = 1
	X = *(*int32)(unsafe.Add(b, _consts[0]))
	bn = *(*float64)(unsafe.Add(b, uint32(a)+624))
	Y = *(*int32)(unsafe.Add(b, uint32(X+base.I32_trunc_sat_f64_u(bn))))
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(Y)
	g = a + 608
h:
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = 1
	bp = *(*float64)(unsafe.Add(b, uint32(g)))
	L = base.F64_add(bp, float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = L
	N = L
q:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	bq = *(*float64)(unsafe.Add(b, uint32(a)+624))
	l = base.I32_trunc_sat_f64_u(bq)
	i = h + l
	n = h + l1
	o = base.I32_wrap_i64(t)
	d = N
r:
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = d
	if o != 72 {
		goto s
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto i
	}
	e = base.I32_trunc_sat_f64_u(d)
t:
	if 2147483646 < uint32(e) {
		goto j
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(b, uint32(i)))
	if uint32(ac) <= uint32(e) {
		goto c
	}
	ad = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if uint32(ad) <= uint32(e) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(b, uint32(i)+4))
	f = *(*int64)(unsafe.Add(b, uint32(h+ae+e<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = f
d:
	x = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = x
	aW = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aW
	if base.I32_wrap_i64(x) != 0 {
		goto v
	}
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = base.F64_convert_i32_u(l)
	y = 72
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	aX = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aX
	Fn9424(m, a+560, a+240, e)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
v:
	aY = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aZ
e:
	z = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = z
	Fn10157(m, a+496, a+224, 267024, 3077664)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = B
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = a1
	Fn9881(m, a+448, a+208, a+192)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+456))
	if 1 < uint64(D+-1) {
		goto w
	}
	O = *(*float64)(unsafe.Add(b, uint32(a)+448))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto k
	}
l:
	bg = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bh
	Fn10157(m, a+496, a+48, 267104, 3077952)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = H
	bi = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bj
	Fn9881(m, a+432, a+32, a+16)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+440))
	if 1 < uint64(J+-1) {
		goto x
	}
	R = *(*float64)(unsafe.Add(b, uint32(a)+432))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto b
	}
m:
	K = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(b, uint32(l0))) = K
	m.G0 = a + 2688
	return
a:
	return
g:
	Fn10017(m, 42, 96968)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ax = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ay
	Fn9872(m, a+496, a+400)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = j
	az = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = az
	if base.I32_wrap_i64(j) != 4 {
		goto y
	}
	u = 1
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = u
	aA = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aB
	v = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = u
	Fn9070(m, a+592, 1, a+368, a+352)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(b, uint32(a)+592))
	N = bo
	goto q
y:
	if j == 1 {
		g = a + 608
		goto h
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aD
	Fn9067(m, a+496, a+384)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = a + 496
	goto h
c:
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = w
	goto d
s:
	if o&-129 != 67 {
		goto z
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aN
	Fn9060(m, a+496, a+304, a+288)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aP
	goto e
i:
	if base.F64_gt(d, float64(0)) != 0 {
		goto A
	}
	p = 0
B:
	e = p
	goto t
A:
	p = -1
	goto B
j:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aH
	Fn9878(m, a+496, a+272, a+256)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aJ
	goto e
u:
	if f&4398046511104 != 0 {
		q = a + 496
		*(*int64)(unsafe.Add(b, uint32(q)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
z:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aT
	Fn9878(m, a+496, a+336, a+320)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aV
	goto e
b:
	d = base.F64_add(d, float64(-1))
	goto r
k:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = a5
	Fn10157(m, a+496, a+160, 97528, 3077736)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = k
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = a6
	Q = *(*float64)(unsafe.Add(b, uint32(a)+592))
	if k != 1 {
		goto C
	}
	if base.F64_eq(Q, float64(2)) != 0 {
		goto n
	}
	goto b
w:
	if D == 0 {
		goto l
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a3
	al = Fn10003(m, a+176)
	b = m.M
	if al == 0 {
		goto l
	}
	goto k
n:
	E = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = E
	Fn10157(m, a+544, a+144, 267208, 3077808)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	br = *(*float64)(unsafe.Add(b, uint32(n)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = br
	G = int64(*(*uint8)(unsafe.Add(b, uint32(n)+144)))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = G
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a7
	Fn10157(m, a+512, a+128, 233960, 3077880)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bf
	Fn9876(m, a+496, a+112, a+96, a+80, a+64)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
C:
	if base.I32_wrap_i64(k) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(Q) != 2 {
		goto b
	}
	goto n
x:
	if J == 0 {
		goto m
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a))) = bl
	as = Fn10003(m, a)
	b = m.M
	if as == 0 {
		goto m
	}
	goto b
	goto b
}
func Fn2598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Z, b, aa, ab, ac, u, d, i, ad, j, r, ae, v, w, x, af int32
	var k, ag, y, ah, ai, aj, e, l, z, f, A, ak, s, al, B, n int32
	var am, o, t, an, C, D, E, ao, ap, g, p, F, G, h, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var c, H, I, aF, aG, aH, aI, aJ, J, K, L, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, N, aU, aV, O, q, P, Q, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, R, be int64
	var bf, S, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, T, U, bK, bL, bM, V, W, X, Y, bN float64
	var bO float64
	Z = m.G0
	b = Z - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+576)) < 131073 {
		goto e
	}
	Fn8678(m, b+576)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	ac = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ac != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
i:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if I&4294967167 != 67 {
		goto j
	}
	Fn9120(m, b+496, 2)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aF
	bE = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bE
	u = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aG == 7 {
		goto k
	}
	i = u
l:
	if i == 0 {
		j = u
		goto m
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = ad
m:
	if j == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[7])))
	if int32(uint32(r)>>16) != j {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	v = d + ae
	w = r & 65535
	x = w << 3
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aH
	bG = *(*float64)(unsafe.Add(a, uint32(v+x+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bG
n:
	J = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = J
	bH = *(*float64)(unsafe.Add(a, uint32(l3)))
	Fn9120(m, b+512, 2)
	a = m.M
	bI = *(*float64)(unsafe.Add(a, uint32(b)+512))
	k = d + base.I32_trunc_sat_f64_u(bI)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = bH
	ag = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ag)
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if y != 0 {
		goto o
	}
	ah = Fn10115(m, 470720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ah)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	aK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	Fn9394(m, b+496, b+256, 2288760, b+240)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
p:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	e = Fn10049(m, aj, 72)
	a = m.M
	l = d + e
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e + 16
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	aN = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	Fn10109(m, e, z, b+224)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	Fn10109(m, e, 1, b+208)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	Fn10109(m, e, 2, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 3
	G = e
	h = b + 464
q:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(G)
	ba = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bd
	Fn9309(m, l0, b+176, b+160)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(R+-1) {
		goto r
	}
	V = *(*float64)(unsafe.Add(a, uint32(l5)))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) != 1 {
		goto c
	}
b:
	m.G0 = b + 2624
	return
a:
	return
j:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	A = f + l1
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aT
	bJ = *(*float64)(unsafe.Add(a, uint32(A)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bJ
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(N+-1) {
		goto s
	}
	T = *(*float64)(unsafe.Add(a, uint32(l4)))
	U = float64(0)
	s = base.F64_gt(T, U) | base.F64_lt(T, U) ^ 1
g:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(s)
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	P = 4691830932804468736
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	aY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
	Fn9876(m, b+496, b+384, b+368, b+352, b+336)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn9120(m, b+496, 2)
	a = m.M
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aZ
	bK = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bK
	B = 0
	bL = *(*float64)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a0 == 7 {
		goto t
	}
	n = B
u:
	if n == 0 {
		o = B
		goto v
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(f+n)+6)))
	o = am
v:
	if o == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+o<<2&28)+uint32(_consts[10])))
	if int32(uint32(t)>>16) != o {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(f+n)+12))
	C = f + an
	D = t & 65535
	E = D << 3
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a1
	bM = *(*float64)(unsafe.Add(a, uint32(C+E+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bM
w:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a5
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	g = Fn10049(m, ap, 72)
	a = m.M
	p = f + g
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = g + 16
	F = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a7
	Fn10109(m, g, F, b+304)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	Fn10109(m, g, 1, b+288)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
	G = g
	h = b + 416
	goto q
k:
	i = base.I32_trunc_sat_f64_u(bF)
	goto l
f:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aJ
	Fn9162(m, b+496, b+272, 470312, 4249896)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(y)
	goto p
s:
	if base.B2i32(N == 0) != 0 {
		s = 1
		goto g
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aV
	ak = Fn10003(m, b+400)
	a = m.M
	s = base.B2i32(ak == 0)
	goto g
t:
	n = base.I32_trunc_sat_f64_u(bL)
	goto u
h:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a3
	Fn9162(m, b+496, b+320, 470312, 4249968)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto w
x:
	Fn10017(m, 42, 96824)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn10017(m, 42, 96824)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(S+-1) {
		goto z
	}
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto d
	}
	goto b
r:
	if R == 0 {
		goto c
	}
	be = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	ar = Fn10003(m, b+144)
	a = m.M
	if ar != 0 {
		goto b
	}
	goto c
d:
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	Fn10157(m, b+496, b+112, 470784, 4250040)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if au != 0 {
		goto A
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(bN) == 0 {
		goto B
	}
A:
	bk = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bn
	Fn10157(m, b+528, b+96, 470784, 4250112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if aw == 0 {
		goto y
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	Fn9166(m, b+496, b+80, 470784, b+64, 4250184, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
B:
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	Fn10157(m, b+496, b+48, 470800, 4250256)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if az != 0 {
		goto C
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(bO) == 0 {
		goto b
	}
C:
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bx
	Fn10157(m, b+496, b+32, 470800, 4250328)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bz
	aB = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if aB == 0 {
		goto x
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	Fn9166(m, b+496, b+16, 470800, b, 4250400, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
z:
	if S == 0 {
		goto b
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	as = Fn10003(m, b+128)
	a = m.M
	if as == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn2602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var N, a, O, P, h, o, d, p, q, e, Q, R, S, T, U, r int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, s, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, i, j, t, aq, ar, u, v, w, as, at int32
	var c, x, y, au, av, aw, z, ax, ay, az, aA, aB, aC, aD, A, B int64
	var aE, aF, aG, aH, aI, aJ, k, aK, aL, aM, aN, f, C, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, D, E, F, G, a1, a2 int64
	var a3, a4, l, a5, a6, a7, a8, g, H, a9, ba, bb, bc, bd, be, I int64
	var bf, bg, bh, bi, n, J, K, L, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv int64
	var bw, bx, by, bz, bA, bB float64
	N = m.G0
	a = N - 3072
	m.G0 = a
	if 33030144 <= uint32(a+1024) {
		goto b
	}
	O = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(O-(a+1024)) < 131073 {
		goto b
	}
	Fn8678(m, a+1024)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	c = 0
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
	h = Fn10114(m, l1, 1)
	b = m.M
	o = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	p = Fn10106(m, o, 2)
	b = m.M
	q = d + p
	*(*int32)(unsafe.Add(b, uint32(q))) = o
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = base.F64_convert_i32_u(p)
	x = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = x
	y = 7
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = y
	e = d + h
	Q = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = y
	au = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = au
	av = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aw
	Fn2601(m, a+992, Q, a+640, a+624, a+608)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	bw = *(*float64)(unsafe.Add(b, uint32(a)+992))
	*(*float64)(unsafe.Add(b, uint32(e)+8)) = bw
	z = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(z)
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto c
	}
	Fn10056(m, h)
	b = m.M
c:
	S = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if S == 0 {
		goto d
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ay
	Fn10157(m, a+960, a+592, 435512, 4330968)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aA
	U = *(*int32)(unsafe.Add(b, uint32(e)))
	r = d + U
	aB = int64(*(*uint8)(unsafe.Add(b, uint32(r)+320)))
	bx = *(*float64)(unsafe.Add(b, uint32(r)+312))
	aC = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aD
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aB
	Fn9551(m, a+896, a+576)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 0
	X = *(*int32)(unsafe.Add(b, _consts[12]))
	Y = Fn10113(m, X+4043, h)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = base.F64_convert_i32_u(Y)
	by = *(*float64)(unsafe.Add(b, uint32(a)+896))
	Z = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(by))+12))
	if Z == W {
		goto e
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = A
	Fn10157(m, a+832, a+560, 97256, 4331040)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aJ
	Fn9870(m, a+864, a+544, a+528, a+512)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = f
	C = 7
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = C
	aO = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = C
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aR
	Fn9876(m, a+848, a+448, a+432, a+416, a+400)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aX
	Fn9870(m, a+976, a+384, a+368, a+352)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	ar = *(*int32)(unsafe.Add(b, uint32(e)))
	u = d + ar
	bi = int64(*(*uint8)(unsafe.Add(b, uint32(u)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bi
	bB = *(*float64)(unsafe.Add(b, uint32(u)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = bB
	v = 0
	w = Fn10106(m, v, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+w))) = v
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = n
	J = 72
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = J
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_convert_i32_u(w)
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = K
	L = 4684027286465282048
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = L
	bj = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = n
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = J
	bn = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = L
	Fn9933(m, a+688, a+96, a+80, a+64, a+48, a+32)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bp
	at = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if at == 0 {
		goto h
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bt
	Fn10004(m, l0, a+16, a)
	b = m.M
i:
	m.G0 = a + 3072
	return
a:
	return
d:
	af = *(*int32)(unsafe.Add(b, uint32(e)))
	s = d + af
	aY = int64(*(*uint8)(unsafe.Add(b, uint32(s)+320)))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aY
	bz = *(*float64)(unsafe.Add(b, uint32(s)+312))
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = bz
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = a0
	Fn9551(m, a+944, a+336)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(b, _consts[12]))
	aj = Fn10113(m, ai+4044, h)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = base.F64_convert_i32_u(aj)
	bA = *(*float64)(unsafe.Add(b, uint32(a)+944))
	ak = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(bA))+12))
	if ak == ah {
		goto j
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = D
	Fn10157(m, a+880, a+320, 97256, 4331112)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = F
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = a4
	Fn9870(m, a+912, a+304, a+288, a+272)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
k:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = g
	H = 7
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = H
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = H
	bb = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bc
	Fn9876(m, a+896, a+208, a+192, a+176, a+160)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(b, _consts[11])))
	i = Fn10049(m, ap, 72)
	b = m.M
	j = d + i
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = i + 16
	t = 0
	*(*int32)(unsafe.Add(b, uint32(j))) = t
	bd = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = be
	Fn10109(m, i, t, a+144)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(j))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = base.F64_convert_i32_u(i)
	I = 72
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = I
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bh
	Fn8742(m, a+976, a+128, a+112)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto g
e:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = k
	aK = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = k
	Fn8733(m, a+864, a+496, a+480, a+464)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto f
j:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = l
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	Fn8733(m, a+912, a+256, a+240, a+224)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto k
h:
	bu = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bv
	goto i
}
func Fn3929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var w, d, c, h, x, ao, ap, aq, ar, as, y, at, au, z, A, av int64
	var aw, ax, ay, az, aA, aB, aC, B, C, D, E, F, e, o, G, H int64
	var I, J, K, f, p, L, N, aD, aE, aF, aG, aH, aI, O, aJ, aK int64
	var P, Q, q, r, aL, aM, aN, aO, R, S, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, b, T, U, bb, bc, bd, V, W, be, bf, X, s, t, i, Y int32
	var bg, bh, Z, bi, aa, bj, ab, ac, ad, bk, ae, j, n, bl, g, af int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, ag, ah, u, ai, aj, bI, v, bJ int32
	var bK, bL, ak, al, k, l, am, an float64
	_, _, _, _ = bd, bf, bg, bx
	w = 0
	ba = m.G0
	b = ba - 2672
	m.G0 = b
	T = -1
	d = w
	c = w
	U = 0
o:
	if T == 1 {
		ad = U
		goto f
	}
	if 33030144 <= uint32(b+608) {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bb-(b+608)) < 131073 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	Fn8678(m, b+608)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
g:
	bd = 0
	V = *(*int32)(unsafe.Add(a, _consts[13]))
	W = V + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = W
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	be = *(*int32)(unsafe.Add(a, _consts[14]))
	if V < be {
		aa = W
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	bf = 0
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	s = *(*int32)(unsafe.Add(a, _consts[14]))
	if X <= s {
		Y = s
		goto p
	}
	t = s
q:
	if t != 0 {
		goto r
	}
	i = 8
s:
	if i < X {
		t = i
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = i
	Y = i
p:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[15]))
	Z = Fn8674(m, bh, Y*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[15])) = Z
	if Z != 0 {
		goto t
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2672
	return
u:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	goto b
a:
	bH = int32(m.ExcTag)
	a5 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bH == 0 {
		goto v
	}
	m.ExcPending = 1
w:
	return
f:
	if ad != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = bk + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	bK = *(*float64)(unsafe.Add(a, uint32(ae)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	ao = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	j = b + 496
	n = b + 344
	bl = m.G0
	g = bl - 48
	m.G0 = g
	af = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if af == 6 {
		goto y
	}
	if af != 33 {
		goto z
	}
	ap = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aq
	Fn8721(m, g+32, g+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = as
	Fn8779(m, j, g)
	a = m.M
i:
	m.G0 = g + 48
	y = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(y+-1) {
		goto A
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+496))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) != 1 {
		goto c
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	Fn9120(m, b+560, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	ax = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ay
	Fn10157(m, b+544, b+312, 376, 4223688)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d
	az = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	Fn9306(m, b+480, b+296, b+280)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(l5)))
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	C = B + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto C
	}
	D = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(D) {
		goto D
	}
	E = D
E:
	e = d
	o = E
j:
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = o
	l = *(*float64)(unsafe.Add(a, uint32(l6)))
	G = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	H = G + -1
	if 3 < uint64(H) {
		goto e
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto F
	}
	I = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(I) {
		goto G
	}
	J = I
H:
	f = c
	p = J
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = e
	L = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	aD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	Fn9895(m, b+464, b+264, b+248, b+232, 2, b+448)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aG
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = by + -1
	bz = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if bz != 9 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = f
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	Fn8778(m, b+416, b+152)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(O+-1) {
		goto J
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+416))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = f
	aV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	Fn8800(m, b+576, b+56, b+40)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
K:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a0
L:
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bG == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = f
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	Fn10004(m, l0, b+24, b+8)
	a = m.M
	goto b
h:
	bj = *(*int32)(unsafe.Add(a, _consts[15]))
	ab = bj + aa*164 + -164
	ac = b + 396
	if ac == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	ad = 0
	goto f
t:
	bi = *(*int32)(unsafe.Add(a, _consts[13]))
	aa = bi
	goto h
r:
	i = t << 1
	goto s
M:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = bs + -1
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bt == br {
		goto N
	}
	z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aw
	Fn10004(m, l0, b+376, b+360)
	a = m.M
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = *(*float64)(unsafe.Add(a, uint32(n)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+base.I32_trunc_sat_f64_u(bL))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[16]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(bo)>>4) & 1)
	goto i
z:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto i
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	Fn10017(m, 42, 243456)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if y == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	bp = Fn10003(m, b+328)
	a = m.M
	if bp != 0 {
		goto B
	}
	goto c
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
d:
	e = d
	o = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto j
C:
	if base.F64_ge(k, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto d
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	F = Fn9997(m, k)
	a = m.M
	e = F
	o = F
	goto j
D:
	E = 9221120237041090560
	goto E
e:
	f = c
	p = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto k
F:
	if base.F64_ge(l, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto e
	}
P:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	K = Fn9997(m, l)
	a = m.M
	f = K
	p = K
	goto k
G:
	J = 9221120237041090560
	goto H
I:
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = e
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	Fn10157(m, b+512, b+216, 97168, 6239040)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = f
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	Fn9870(m, b+592, b+200, b+184, b+168)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto L
l:
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	Fn10157(m, b+400, b+120, 97168, 4223760)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = e
	aL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	aM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	Fn9870(m, b+576, b+104, b+88, b+72)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto K
J:
	if O == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = f
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	bA = Fn10003(m, b+136)
	a = m.M
	if bA == 0 {
		goto m
	}
	goto l
v:
	ag = int32(a5)
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	u = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = b + 396
	aj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aj == 0 {
		goto n
	}
	if ai == 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if bI == ai {
		goto Q
	}
	v = 0
R:
	if v != 0 {
		a6 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
		a7 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
		T = v
		d = a6
		c = a7
		U = ah
		goto o
	}
	Fn66(m, u, ah)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	v = aj
	goto R
}
func Fn4766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var T, a, U, V, W, X, Y, Z, i, aa, k, ab, ac, ad, ae, af int32
	var l, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var c, g, n, av, aw, ax, ay, az, aA, o, aB, aC, f, aD, aE, aF int64
	var p, q, j, r, h, s, t, aG, aH, u, v, w, x, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, y, z, aQ, aR, A, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, B, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, C, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, D, E, F, d, G, H, I int64
	var bl, bm, bn, bo, bp, bq, J, K, e, L, N, O, P, br, bs int64
	var Q, R, bt, bu, bv, S, bw float64
	T = m.G0
	a = T - 2992
	m.G0 = a
	if 33030144 <= uint32(a+928) {
		goto c
	}
	U = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(U-(a+928)) < 131073 {
		goto c
	}
	Fn8678(m, a+928)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	c = 0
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
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = g
	n = 4684097655209459712
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	Fn9329(m, a+896, a+512, a+496)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aw
	Fn9896(m, a+880, a+480)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aA
	Fn9603(m, a+912, a+464, a+448)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+920))
	if 1 < uint64(o+-1) {
		goto h
	}
	Q = *(*float64)(unsafe.Add(b, uint32(a)+912))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto d
	}
e:
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = K
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = e
	L = 7
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = L
	N = 4684098479843180544
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = e
	P = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	Fn9118(m, a+752, a+64, a+48, a+32, a+16)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a))) = bs
	Fn10015(m, a)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = f
	aD = *(*int64)(unsafe.Add(b, uint32(a)+920))
	i = base.I32_wrap_i64(aD)
	if uint32(i+-80) < 12 {
		h = f
		goto b
	}
	if i == 72 {
		h = f
		goto b
	}
	if i == 195 {
		h = f
		goto b
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aF
	Fn9115(m, a+2976, a+416)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = p
	Fn10116(m, a+400)
	b = m.M
	bt = *(*float64)(unsafe.Add(b, uint32(a)+896))
	k = base.I32_trunc_sat_f64_u(bt)
	j = *(*int64)(unsafe.Add(b, uint32(a)+904))
	r = j & 4294967295
	if r != 0 {
		goto f
	}
	if k != 0 {
		goto f
	}
	h = j
b:
	s = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = s
	t = 1
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = t
	aG = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = t
	Fn9878(m, a+2976, a+336, a+320)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = v
	w = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = w
	x = 1
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = u
	aI = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aJ
	Fn9878(m, a+832, a+304, a+288)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = 0
	A = h
i:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aT
	if A != 0 {
		goto j
	}
	if l == 0 {
		goto k
	}
j:
	Fn10117(m)
	b = m.M
	aU = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aV
	Fn9116(m, a+2976, a+272)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
k:
	aW = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aZ
	Fn9878(m, a+2976, a+256, a+240)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = B
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = a0
	if base.I32_wrap_i64(B) != 72 {
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = 1
	ai = *(*int32)(unsafe.Add(b, _consts[0]))
	bu = *(*float64)(unsafe.Add(b, uint32(a)+896))
	aj = *(*int32)(unsafe.Add(b, uint32(ai+base.I32_trunc_sat_f64_u(bu))))
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = base.F64_convert_i32_u(aj)
m:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = a6
	al = *(*int32)(unsafe.Add(b, uint32(a)+856))
	if al != 1 {
		goto n
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a8
o:
	bv = *(*float64)(unsafe.Add(b, uint32(a)+640))
	S = base.F64_add(bv, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+2976)) = S
	C = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = C
	bb = *(*int64)(unsafe.Add(b, uint32(a)+888))
	if bb != C {
		goto p
	}
	bw = *(*float64)(unsafe.Add(b, uint32(a)+880))
	if base.F64_gt(bw, S) != 0 {
		goto g
	}
q:
	as = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if as == 0 {
		goto r
	}
	bp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bq
s:
	m.G0 = a + 2992
	return
h:
	if o == 0 {
		goto e
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aC
	Z = Fn10003(m, a+432)
	b = m.M
	if Z == 0 {
		goto e
	}
	goto d
f:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aL
	Fn8912(m, a+2976, a+384)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aP
	Fn9207(m, a+2976, a+368)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = y
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aR
	Fn9207(m, a+832, a+352)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	l = base.B2i32(r == 0) | base.B2i32(k != 0)
	A = j
	goto i
l:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a2
	Fn9872(m, a+2976, a+224)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = a4
	goto m
n:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ba
	Fn9062(m, a+640, a+208)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto o
g:
	bg = *(*int64)(unsafe.Add(b, uint32(a)+872))
	if bg&4294967167 != 67 {
		goto t
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = bi
u:
	D = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = 4684099854232715264
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = F
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = d
	Fn10143(m, a+800, 3, a+592)
	b = m.M
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = d
	H = 7
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = d
	I = 4680777130093576192
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	bl = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bm
	Fn9125(m, a+576, a+144, a+128, a+112, a+96)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bo
	Fn10015(m, a+80)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bc = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bf
	an = Fn10149(m, a+192, a+176)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 1 {
		goto q
	}
	goto g
t:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bk
	Fn9072(m, a+2976, a+160)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto u
r:
	J = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(b, uint32(l0))) = J
	goto s
}
func Fn4812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ad, b, ae, af, ag, z, p, c, ah, A, ai, aj, e, ak, al, am int32
	var an, ao, ap, aq, ar int32
	var j, as, at, au, av, q, aw, ax, B, ay, az, aA, C, aB, k, D int64
	var E, aC, r, aD, l, F, G, H, aE, s, I, J, K, aF, t, L int64
	var N, O, aG, u, aH, aI, aJ, aK, aL, aM, aN, aO, aP, v, aQ, n int64
	var P, Q, R, aR, w, S, T, U, aS, x, V, W, X, Y, aT, y int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, Z, aa, o, ab, ac, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var f, bf, bg, bh, bi, d, bj, g, bk, h, i, bl float64
	ad = m.G0
	b = ad - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ae-(b+592)) < 131073 {
		goto h
	}
	Fn8678(m, b+592)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	ag = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if ag != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
o:
	as = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = av
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	z = 4
	Fn9120(m, b+544, z)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+544))
	c = p + base.I32_trunc_sat_f64_u(bf)
	bg = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bg
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = f
	ah = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681621555023708160
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(q)
	aw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aw)
	bh = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bh
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ax)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17])))
	if A != 0 {
		goto p
	}
	ai = Fn10115(m, 181024)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(ai)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	ay = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	Fn9394(m, b+496, b+304, 2167080, b+288)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
q:
	e = p + l1
	bi = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bi
	C = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	k = *(*int64)(unsafe.Add(a, uint32(b)+552))
	d = *(*float64)(unsafe.Add(a, uint32(b)+544))
	Fn10157(m, b+560, b+272, 100192, 2773896)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aC
	bj = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	Fn10157(m, b+496, b+256, 111736, 2773968)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	aD = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aD
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	g = *(*float64)(unsafe.Add(a, uint32(b)+560))
	F = r + -1
	if 3 < uint64(F) {
		goto b
	}
	switch base.I32_wrap_i64(F) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	G = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(G) {
		goto s
	}
	H = G
t:
	s = H
i:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	I = k + -1
	if 3 < uint64(I) {
		goto c
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	J = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(J) {
		goto v
	}
	K = J
w:
	t = K
j:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	L = q + -1
	if 3 < uint64(L) {
		goto d
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	N = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(N) {
		goto y
	}
	O = N
z:
	u = O
k:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	aH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	Fn9895(m, b+496, b+240, b+224, b+208, 5, b+424)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aN
	bk = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bk
	aO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	Fn10157(m, b+496, b+192, 127048, 2774040)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aQ
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+560))
	P = v + -1
	if 3 < uint64(P) {
		goto e
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto A
	}
	Q = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(Q) {
		goto B
	}
	R = Q
C:
	w = R
l:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	S = k + -1
	if 3 < uint64(S) {
		goto f
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto D
	}
	T = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(T) {
		goto E
	}
	U = T
F:
	x = U
m:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	W = V + -1
	if 3 < uint64(W) {
		goto g
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto G
	}
	X = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(X) {
		goto H
	}
	Y = X
I:
	y = Y
n:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	aU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	Fn9895(m, b+496, b+176, b+160, b+144, 5, b+352)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a0
	bl = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bl
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	Fn10157(m, b+496, b+128, 139696, 2774112)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aa
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	ac = 4684039930849001472
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	Fn9924(m, b+496, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == 0 {
		goto J
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn10004(m, l0, b+16, b)
	a = m.M
K:
	m.G0 = b + 2640
	return
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto q
b:
	s = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
r:
	if base.F64_ge(g, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	aE = Fn9997(m, g)
	a = m.M
	s = aE
	goto i
s:
	H = 9221120237041090560
	goto t
c:
	t = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
u:
	if base.F64_ge(d, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	aF = Fn9997(m, d)
	a = m.M
	t = aF
	goto j
v:
	K = 9221120237041090560
	goto w
d:
	u = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
x:
	if base.F64_ge(f, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	aG = Fn9997(m, f)
	a = m.M
	u = aG
	goto k
y:
	O = 9221120237041090560
	goto z
e:
	w = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
A:
	if base.F64_ge(h, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	aR = Fn9997(m, h)
	a = m.M
	w = aR
	goto l
B:
	R = 9221120237041090560
	goto C
f:
	x = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto m
D:
	if base.F64_ge(d, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto f
	}
P:
	aS = Fn9997(m, d)
	a = m.M
	x = aS
	goto m
E:
	U = 9221120237041090560
	goto F
g:
	y = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
G:
	if base.F64_ge(i, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
Q:
	aT = Fn9997(m, i)
	a = m.M
	y = aT
	goto n
H:
	Y = 9221120237041090560
	goto I
J:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	goto K
}
func Fn5214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ai, b, aj, ak, al, am, an, ao, ap, aq, ar, y, c, g, as, h int32
	var n, at, z, A, B, au, av, aw, C, D, E, ax, ay, az, F, i int32
	var aA, j, o, aB, G, H, I, aC, aD, aE, J, K, L, N, k, aF int32
	var l, p, aG, O, P, Q, aH, aI, aJ, aK, aL int32
	var d, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, R int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, q, bb, S, T, bc int64
	var bd, be, bf, bg, bh, bi, bj, U, V, bk, bl, W, X, bm, bn, bo int64
	var bp, bq, br, bs, bt, r, bu, Y, Z, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, s, t, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, e, aa, u, ab, ac, v, ad, bQ, bR, bS, f, ae, w float64
	var af, ag, x, ah, bT, bU float64
	ai = m.G0
	b = ai - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aj-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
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
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto g
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aP
	Fn9166(m, b+528, b+384, 97528, b+368, 3093360, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	Fn10157(m, b+512, b+352, 45288, 3093432)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if ao == 0 {
		goto h
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aX
	Fn9166(m, b+496, b+336, 128040, b+320, 3093504, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	Fn10157(m, b+448, b+304, 128032, 3093576)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = R
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a0
	if base.I32_wrap_i64(R) == 0 {
		goto i
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a4
	Fn9166(m, b+448, b+288, 128040, b+272, 3093648, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a6
	y = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = *(*float64)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a7 == 7 {
		goto j
	}
	g = y
k:
	if g == 0 {
		h = y
		goto l
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = as
l:
	if h == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[18])))
	if int32(uint32(n)>>16) != h {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	z = c + at
	A = n & 65535
	B = A << 3
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a8
	bO = *(*float64)(unsafe.Add(a, uint32(z+B+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bO
m:
	q = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = q
	bb = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bb
	if base.I32_wrap_i64(q) != 4 {
		goto n
	}
	S = 4638707616191610880
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = S
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	bc = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	Fn9070(m, b+448, 6, b+224, b+208)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bf
	bP = *(*float64)(unsafe.Add(a, uint32(b)+512))
	v = bP
o:
	ad = float64(0)
	if base.F64_gt(v, ad)|base.F64_lt(v, ad) != 1 {
		goto p
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	Fn10157(m, b+448, b+192, 244576, 3093792)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	Fn10157(m, b+464, b+176, 45288, 3093864)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	X = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	bm = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	Fn9873(m, b+448, b+160, b+144, b+128)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
p:
	F = 0
	bQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bq == 7 {
		goto q
	}
	i = F
r:
	if i == 0 {
		j = F
		goto s
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aA
s:
	if j == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[19])))
	if int32(uint32(o)>>16) != j {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	G = c + aB
	H = o & 65535
	I = H << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = br
	bR = *(*float64)(unsafe.Add(a, uint32(G+I+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bR
t:
	r = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	bu = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bu
	if base.I32_wrap_i64(r) != 4 {
		goto u
	}
	Y = 4661225614328463360
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Z
	bv = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn9070(m, b+448, 6, b+80, b+64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	bS = *(*float64)(unsafe.Add(a, uint32(b)+512))
	x = bS
v:
	ah = float64(0)
	if base.F64_gt(x, ah)|base.F64_lt(x, ah) != 1 {
		goto w
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bC
	N = 0
	bT = *(*float64)(unsafe.Add(a, uint32(l1)))
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bD == 7 {
		goto x
	}
	k = N
y:
	if k == 0 {
		l = N
		goto z
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aF
z:
	if l == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[20])))
	if int32(uint32(p)>>16) != l {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	O = c + aG
	P = p & 65535
	Q = P << 3
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bE
	bU = *(*float64)(unsafe.Add(a, uint32(O+Q+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bU
f:
	s = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
	Fn9870(m, b+448, b+32, b+16, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
w:
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	m.G0 = b + 2592
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96824)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g = base.I32_trunc_sat_f64_u(bN)
	goto k
c:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	Fn9162(m, b+448, b+256, 244056, 3093720)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto m
n:
	if q == 1 {
		C = b + 528
		goto A
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	Fn9067(m, b+448, b+240)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	C = b + 448
A:
	e = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
C:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	ac = base.F64_convert_i32_u(E & 128)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ac
	v = ac
	goto o
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		D = 0
		goto D
	}
	aa = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aa)), e)
	if base.F64_lt(u, float64(0)) != 0 {
		goto E
	}
	ab = u
F:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
D:
	E = D
	goto C
E:
	ab = base.F64_add(u, aa)
	goto F
q:
	i = base.I32_trunc_sat_f64_u(bQ)
	goto r
d:
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	Fn9162(m, b+448, b+112, 244056, 3093936)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto t
u:
	if r == 1 {
		J = b + 528
		goto G
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	Fn9067(m, b+448, b+96)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	J = b + 448
G:
	f = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
I:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	ag = base.F64_convert_i32_u(L & 4096)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ag
	x = ag
	goto v
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		K = 0
		goto J
	}
	ae = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ae)), f)
	if base.F64_lt(w, float64(0)) != 0 {
		goto K
	}
	af = w
L:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(af))
J:
	L = K
	goto I
K:
	af = base.F64_add(w, ae)
	goto L
x:
	k = base.I32_trunc_sat_f64_u(bT)
	goto y
e:
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	Fn9162(m, b+448, b+48, 262432, 3094008)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, b, Y, Z, q, d, e, aa, f, k, ab, r, s, t, ac, ad int32
	var u, g, ae, h, l, af, v, w, x, ag, ah, y, i, ai, j, n int32
	var aj, z, A, B, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay int32
	var c, az, aA, aB, aC, aD, aE, o, p, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, C, D, E, F, aN, aO, aP, aQ, aR, aS, aT, aU, G, H, aV int64
	var aW, aX, aY, aZ, a0, I, J, a1, a2, a3, a4, K, L, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, bg, N, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, O, P, Q, bt, bu, bv, bw, bx, by, bz int64
	var bA, R, S, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, T, U, V, W float64
	X = m.G0
	b = X - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Y-(b+656)) < 131073 {
		goto e
	}
	Fn8678(m, b+656)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aA
	q = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aB == 7 {
		goto k
	}
	e = q
l:
	if e == 0 {
		f = q
		goto m
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = aa
m:
	if f == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[21])))
	if int32(uint32(k)>>16) != f {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	r = d + ab
	s = k & 65535
	t = s << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aC
	bG = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bG
n:
	o = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aI
	Fn9870(m, b+512, b+448, b+432, b+416)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = 0
	bH = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aJ == 7 {
		goto o
	}
	g = u
p:
	if g == 0 {
		h = u
		goto q
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = ae
q:
	if h == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[22])))
	if int32(uint32(l)>>16) != h {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	v = d + af
	w = l & 65535
	x = w << 3
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aK
	bI = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bI
r:
	C = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = D
	E = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = E
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	Fn9870(m, b+512, b+384, b+368, b+352)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aQ
	y = 0
	bJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aR == 7 {
		goto s
	}
	i = y
t:
	if i == 0 {
		j = y
		goto u
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = ai
u:
	if j == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[23])))
	if int32(uint32(n)>>16) != j {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	z = d + aj
	A = n & 65535
	B = A << 3
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aS
	bK = *(*float64)(unsafe.Add(a, uint32(z+B+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bK
v:
	G = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aY
	Fn10157(m, b+576, b+320, 124488, 3308424)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a0
	Fn10157(m, b+560, b+304, 207456, 3308496)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if I == 0 {
		goto w
	}
	if I != 7 {
		goto i
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(bL) != 0 {
		goto i
	}
w:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = J
x:
	K = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = K
	L = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = L
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	bd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	Fn9924(m, b+512, b+272, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	Fn10157(m, b+640, b+176, 127256, 3308640)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(N+-1) {
		goto y
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+640))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto j
	}
b:
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	Fn10157(m, b+512, b+96, 129200, 3308784)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	Fn10157(m, b+624, b+80, 127232, 3308856)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(Q+-1) {
		goto z
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+624))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto c
	}
d:
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE
	m.G0 = b + 2704
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(bF)
	goto l
f:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aE
	Fn9162(m, b+512, b+464, 262600, 3308208)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(bH)
	goto p
g:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aM
	Fn9162(m, b+512, b+400, 268080, 3308280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto r
s:
	i = base.I32_trunc_sat_f64_u(bJ)
	goto t
h:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	Fn9162(m, b+512, b+336, 281288, 3308352)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto v
i:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a2
	Fn10157(m, b+528, b+288, 269256, 3308568)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a4
	goto x
j:
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	Fn10157(m, b+608, b+144, 127256, 3308712)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	Fn5266(m, b+512, b+128, b+112)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
y:
	if N == 0 {
		goto b
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	aq = Fn10003(m, b+160)
	a = m.M
	if aq == 0 {
		goto b
	}
	goto j
c:
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	Fn10157(m, b+592, b+48, 129200, 3308928)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	Fn10157(m, b+512, b+32, 127232, 3309000)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = S
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn5266(m, b+512, b+16, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto d
z:
	if Q == 0 {
		goto d
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	av = Fn10003(m, b+64)
	a = m.M
	if av == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn5551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, b, L, N, t, c, g, O, h, o, P, u, v, w, Q, R int32
	var S, T, U, V, W, X, p, x, Y, Z, aa, ab, ac, i, q, ad int32
	var y, z, A, ae, af, ag, ah, ai, aj, B, j, ak, k, r, al, C int32
	var D, E, am, an, ao, ap int32
	var d, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, e, F, G, H, I, aI, s, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, l, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, n, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, J int64
	var bQ, bR, f, bS, bT, bU, bV, bW float64
	K = m.G0
	b = K - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(L-(b+720)) < 131073 {
		goto c
	}
	Fn8678(m, b+720)
	a = m.M
	N = m.ExcPending
	if N != 0 {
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
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ar
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if as == 7 {
		goto i
	}
	g = t
j:
	if g == 0 {
		h = t
		goto k
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = O
k:
	if h == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[24])))
	if int32(uint32(o)>>16) != h {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	u = c + P
	v = o & 65535
	w = v << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	bR = *(*float64)(unsafe.Add(a, uint32(u+w+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bR
l:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = az
	Fn10157(m, b+672, b+520, 111736, 5918352)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aC
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aH
	Fn9876(m, b+624, b+504, b+488, b+472, b+456)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	T = *(*int32)(unsafe.Add(a, _consts[12]))
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	G = F + -1
	if 3 < uint64(G) {
		goto b
	}
	switch base.I32_wrap_i64(G) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	H = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(H) {
		goto n
	}
	I = H
o:
	s = I
e:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aO
	Fn9927(m, b+704, 2, T+7349, b+440, l1, b+424, b+408, 1, b+568)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	Fn9115(m, b+688, b+392)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aS
	Fn10116(m, b+376)
	a = m.M
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	aT = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aU
	W = Fn9956(m, b+360, b+344, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto p
	}
	bS = *(*float64)(unsafe.Add(a, uint32(l2)))
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aV == 7 {
		goto q
	}
	p = 0
r:
	x = c + p
s:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	Fn9957(m, b+624, b+328)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a1
	Z = Fn9958(m, b+312)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto t
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	Fn9477(m, b+624, b+296)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a5
t:
	if p != 0 {
		goto u
	}
	i = 0
v:
	if i == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+5918424+i<<2&28)))
	if int32(uint32(q)>>16) != i {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = c + ad
	z = q & 65535
	A = z << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a6
	bT = *(*float64)(unsafe.Add(a, uint32(y+A+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bT
w:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bc
	Fn10157(m, b+640, b+264, 111736, 5918496)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bm
	Fn9933(m, b+624, b+248, b+232, b+216, b+200, b+184)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	bn = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bo
	ah = Fn9956(m, b+168, b+152, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto s
	}
p:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if bp != 0 {
		goto x
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(bU) == 0 {
		goto y
	}
x:
	Fn10117(m)
	a = m.M
	bq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = br
	Fn9116(m, b+624, b+136)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
y:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bt
	B = 0
	bV = *(*float64)(unsafe.Add(a, uint32(l2)))
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bu == 7 {
		goto z
	}
	j = B
A:
	if j == 0 {
		k = B
		goto B
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = ak
B:
	if k == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[25])))
	if int32(uint32(r)>>16) != k {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	C = c + al
	D = r & 65535
	E = D << 3
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bv
	bW = *(*float64)(unsafe.Add(a, uint32(C+E+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bW
h:
	by = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	Fn10157(m, b+624, b+104, 111736, 5918640)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	Fn10157(m, b+656, b+88, 3152, 5918712)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	bK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	Fn9933(m, b+624, b+72, b+56, b+40, b+24, b+8)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		J = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
		*(*int64)(unsafe.Add(a, uint32(l0))) = J
		m.G0 = b + 2768
		return
	}
a:
	return
i:
	g = base.I32_trunc_sat_f64_u(bQ)
	goto j
d:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = av
	Fn9162(m, b+624, b+536, 871928, 5918280)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto l
b:
	s = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto e
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
C:
	aI = Fn9997(m, f)
	a = m.M
	s = aI
	goto e
n:
	I = 9221120237041090560
	goto o
q:
	p = base.I32_trunc_sat_f64_u(bS)
	goto r
u:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(x)+6)))
	i = ac
	goto v
f:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a8
	Fn9162(m, b+624, b+280, 871960, 5918424)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto w
z:
	j = base.I32_trunc_sat_f64_u(bV)
	goto A
g:
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bx
	Fn9162(m, b+624, b+120, 872024, 5918568)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn5667(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, b, ad, ae, j, f, af, ag, ah, ai, aj, v, g, w, p, ak int32
	var al, am, x, an, ao, ap, aq, ar, as, at, y, l, au, av, aw, z int32
	var n, A, B, q, ax, ay, k, C, D, az, aA, aB, E, F, G, H int32
	var I, aC, J, K, aD, L, aE, aF, aG int32
	var e, aH, aI, aJ, r, aK, aL, aM, aN, h, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, N, O, a4, P, a5, a6 int64
	var a7, Q, R, S, o, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, T, bA, U, V, W, X, bB, bC, bD, bE, bF, bG, Y int64
	var Z, c, d, bH, bI, s, bJ, bK, bL, bM, bN, i, bO, bP, aa, t float64
	var ab, u, bQ float64
	_ = af
	ac = m.G0
	b = ac - 2672
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ad-(b+608)) < 131073 {
		goto g
	}
	Fn8678(m, b+608)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = float64(0)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = base.B2i32(f != 72)
	c = Z
	d = Z
o:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = d
	if f != 72 {
		goto p
	}
	bH = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(bH))))
	s = base.F64_convert_i32_u(ag)
	r = 1
q:
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = r
	if r != 1 {
		goto r
	}
	if base.F64_lt(d, s) != 0 {
		goto h
	}
s:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = T
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bA
	L = base.I32_wrap_i64(T)
	if L != 72 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = c
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bQ))
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = U
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	W = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = W
	X = 2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	bB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	Fn9083(m, b+2656, b+352, b+336, b+320)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
i:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 2672
	return
a:
	return
p:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	Fn9872(m, b+2656, b+432)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	bI = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	s = bI
	r = aJ
	goto q
h:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = d
	if f != 72 {
		goto u
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto j
	}
	g = base.I32_trunc_sat_f64_u(d)
v:
	if 2147483646 < uint32(g) {
		goto k
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto k
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = base.I32_trunc_sat_f64_u(bJ)
	p = j + w
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ak) <= uint32(g) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(al) <= uint32(g) {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+am+g<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = h
d:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = O
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a4
	if base.I32_wrap_i64(O) != 0 {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(w)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	Fn9424(m, b+528, b+208, g)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
x:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a7
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = R
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = d
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	bc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	Fn9876(m, b+496, b+192, b+176, b+160, b+144)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if as != 2 {
		u = c
		goto f
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(bK) != 1 {
		u = c
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = c
	if f == 72 {
		goto y
	}
	if f == 81 {
		goto z
	}
	if f != 0 {
		goto A
	}
	Fn10017(m, 42, 96824)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aN
	ai = Fn10149(m, b+416, b+400)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != -1 {
		goto s
	}
	goto h
c:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = N
	goto d
u:
	if f&-129 != 67 {
		goto B
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aV
	Fn9060(m, b+2656, b+272, b+256)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aX
	goto e
j:
	if base.F64_gt(d, float64(0)) != 0 {
		goto C
	}
	v = 0
D:
	g = v
	goto v
C:
	v = -1
	goto D
k:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	Fn9878(m, b+544, b+240, b+224)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
w:
	if h&4398046511104 != 0 {
		x = b + 2656
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
B:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	Fn9878(m, b+2656, b+304, b+288)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a3
	goto e
f:
	c = u
	d = base.F64_add(d, float64(1))
	goto o
b:
	u = base.F64_add(c, float64(1))
	goto f
A:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	Fn9292(m, b+2656, b+32, b+16, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
z:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if bl != 1 {
		goto E
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+576))
	i = bM
F:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto l
	}
	n = base.I32_trunc_sat_f64_u(c)
G:
	if base.F64_ne(c, base.F64_convert_i32_u(n)) != 0 {
		goto b
	}
	bO = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = j + base.I32_trunc_sat_f64_u(bO)
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != -1 {
		I = B
		goto H
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
	q = b + 112
	ax = 0
	ay = m.G0
	k = ay - 16
	m.G0 = k
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = *(*float64)(unsafe.Add(a, uint32(q)))
	D = C + base.I32_trunc_sat_f64_u(bP)
	az = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(az-aA+C)))
	if aB&2147483647 == 2147483646 {
		H = ax
		goto I
	}
	bs = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bt
	E = Fn9061(m, k)
	a = m.M
	F = 0
	if F < E {
		goto J
	}
	G = F
K:
	H = G
I:
	m.G0 = k + 16
	I = H
H:
	if uint32(I) <= uint32(n) {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
M:
	*(*uint8)(unsafe.Add(a, uint32(j+aC+n)+4)) = uint8(K)
	goto b
y:
	bL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto m
	}
	l = base.I32_trunc_sat_f64_u(c)
N:
	if 2147483646 < uint32(l) {
		goto n
	}
	if base.F64_ne(c, base.F64_convert_i32_u(l)) != 0 {
		goto n
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	Fn10112(m, base.I32_trunc_sat_f64_u(bL), l, b+48)
	a = m.M
	goto b
m:
	if base.F64_gt(c, float64(0)) != 0 {
		goto O
	}
	y = 0
P:
	l = y
	goto N
O:
	y = -1
	goto P
n:
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	Fn9292(m, b+2656, b+96, b+80, b+64)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
E:
	av = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if av != 1 {
		goto Q
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bn
R:
	bN = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	i = bN
	goto F
Q:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bp
	Fn9062(m, b+2656, b+128)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto R
l:
	if base.F64_gt(c, float64(0)) != 0 {
		goto S
	}
	z = 0
T:
	n = z
	goto G
S:
	z = -1
	goto T
J:
	G = E
	goto K
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		J = 0
		goto U
	}
	aa = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aa)), i)
	if base.F64_lt(t, float64(0)) != 0 {
		goto V
	}
	ab = t
W:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
U:
	K = J
	goto M
V:
	ab = base.F64_add(t, aa)
	goto W
X:
	Fn10017(m, 42, 96824)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = c
	if L == 0 {
		goto X
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bG
	Fn9166(m, b+2656, b+384, 352, b+368, 4757352, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn5771(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, b, X, Y, Z, e, c, aa, ab, ac, ad, p, f, ae, g, l int32
	var af, q, r, s, h, ag, i, n, ah, t, u, v, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, w, j, as, k, o, at, x, y, z, au int32
	var av, aw, ax, ay int32
	var d, A, az, aA, aB, aC, aD, aE, aF, B, aG, C, aH, aI, aJ, aK int64
	var aL, D, aM, E, aN, aO, aP, F, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, G, a3, H, a4, a5, a6, I, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, J, bg, bh, bi, bj, bk, K, bl, bm, bn, L int64
	var bo, N, O, P, Q, R, bp, bq, br, bs, bt, bu, bv, S int64
	var bw, T, bx, U, by, bz, bA, bB, bC, bD, bE, V, bF, bG, bH, bI float64
	W = m.G0
	b = W - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(X-(b+688)) < 131073 {
		goto b
	}
	Fn8678(m, b+688)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	Z = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bw = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = A
	az = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	Fn10157(m, b+656, b+480, 3152, 6140688)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aB
	Fn10157(m, b+640, b+464, 139696, 6140760)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aD
	ac = Fn10129(m, b+448, 98904, 14)
	a = m.M
	if ac != 0 {
		goto h
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aF
	ad = Fn10129(m, b+288, 599464, 10)
	a = m.M
	if ad == 0 {
		goto c
	}
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	T = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = T
	p = 0
	if B == 7 {
		goto i
	}
	f = p
j:
	if f == 0 {
		g = p
		goto k
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = ae
k:
	if g == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[26])))
	if int32(uint32(l)>>16) != g {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	q = e + af
	r = l & 65535
	s = r << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	bx = *(*float64)(unsafe.Add(a, uint32(q+s+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bx
l:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a2
	bC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bC
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a3
	Fn10157(m, b+576, b+256, 111736, 6141192)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bD
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	Fn10157(m, b+544, b+240, 3152, 6141264)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	Fn10157(m, b+528, b+224, 111688, 6141336)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	bE = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bE
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	bf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	Fn9933(m, b+496, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = J
	V = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = V
	w = 0
	if J == 7 {
		goto m
	}
	j = w
n:
	if j == 0 {
		k = w
		goto o
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(e+j)+6)))
	k = as
o:
	if k == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+k<<2&28)+uint32(_consts[27])))
	if int32(uint32(o)>>16) != k {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+j)+12))
	x = e + at
	y = o & 65535
	z = y << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bg
	bF = *(*float64)(unsafe.Add(a, uint32(x+z+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bF
f:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bk
	bG = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bG
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	bl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	Fn10157(m, b+496, b+112, 111736, 6141480)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bn
	bH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bH
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	bo = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	Fn10157(m, b+496, b+96, 3152, 6141552)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn10157(m, b+496, b+80, 599480, 6141624)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Q
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = R
	bI = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bI
	bp = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	bv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	Fn9933(m, b+496, b+64, b+48, b+32, b+16, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
c:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = b + 2736
	return
a:
	return
d:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	Fn9162(m, b+496, b+272, 871976, 6141120)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto l
h:
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = C
	U = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = U
	if C == 7 {
		goto p
	}
	h = 0
q:
	if h == 0 {
		i = Z
		goto r
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = ag
r:
	if i == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[28])))
	if int32(uint32(n)>>16) != i {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	t = e + ah
	u = n & 65535
	v = u << 3
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aH
	by = *(*float64)(unsafe.Add(a, uint32(t+v+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = by
s:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aL
	bz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bz
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	aM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aM
	Fn10157(m, b+576, b+416, 111736, 6140904)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bA
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	Fn10157(m, b+544, b+400, 3152, 6140976)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aP
	Fn10157(m, b+528, b+384, 129200, 6141048)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	bB = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bB
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	aY = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	Fn9933(m, b+496, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
i:
	f = base.I32_trunc_sat_f64_u(T)
	goto j
p:
	h = base.I32_trunc_sat_f64_u(U)
	goto q
g:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aJ
	Fn9162(m, b+496, b+432, 871976, 6140832)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto s
m:
	j = base.I32_trunc_sat_f64_u(V)
	goto n
e:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	Fn9162(m, b+496, b+128, 871976, 6141408)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5931(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, L, e, c, N, O, h, P, Q, R, S, i, T, U int32
	var V, W, X, Y, j, Z, aa, ab, ac, f, ad, ae, af, ag, ah, g int32
	var ai, aj int32
	var d, k, ak, al, am, l, n, o, p, an, ao, q, r, s, t, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, u int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, v, w, aN, aO, aP, aQ, aR, aS int64
	var x, aT, aU, y, z, A, aV, aW, aX, aY, aZ, a0, B, C, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, ba, D, bb, bc, E, bd, be, F, G int64
	var bf, bg, bh, bi int64
	var bj, H, I, bk, bl, bm, bn float64
	J = m.G0
	b = J - 2848
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+784)) < 131073 {
		goto d
	}
	Fn8678(m, b+784)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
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
	Fn9120(m, b+752, 12)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = *(*float64)(unsafe.Add(a, uint32(b)+752))
	c = e + base.I32_trunc_sat_f64_u(bj)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4340410370284600381
	N = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(N)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4693144230724370432
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4693144162004893696
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4691318835263832064
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4691409544973123584
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4691409682412077056
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4691409819851030528
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4691409957289984000
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4686004208372023296
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4693144299443847168
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4691424938135912448
	O = 10
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(O)
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	if h != 0 {
		goto i
	}
	P = Fn10115(m, 570104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(P)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	ak = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = am
	Fn9394(m, b+2832, b+496, 2334696, b+480)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
j:
	l = 67
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
	n = 4693142306579021824
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = n
	o = 4693145192797044736
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	an = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	Fn9432(m, b+2832, b+464, b+448, b+432)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = 4693142375298498560
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = q
	r = 67
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	s = 4693145330235998208
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	ap = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aq
	Fn9432(m, b+2832, b+416, b+400, b+384)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = as
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 1 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	Fn9290(m, b+2832, b+336, b+320)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ay
l:
	u = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(u+-1) {
		goto m
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+752))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto e
	}
f:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = v
	w = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = w
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	X = Fn10149(m, b+256, b+240)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != -1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = 0
	if i != 195 {
		goto g
	}
	bk = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = e + base.I32_trunc_sat_f64_u(bk)
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if Z < 1 {
		goto g
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aa)
o:
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	aT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	y = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	Fn9904(m, b+720, b+192, b+176)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if f < 6 {
		goto b
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bl) == 0) != 0 {
		goto b
	}
	if f|128 == 195 {
		goto b
	}
	z = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	aV = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	Fn9293(m, b+2832, b+160, b+144)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aY
p:
	B = 4691425213013819392
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	Fn9233(m, b+2832, b+128, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a4
	if f != 72 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	bm = *(*float64)(unsafe.Add(a, uint32(b)+720))
	af = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bm))))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(af)
r:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	Fn9937(m, b+688, b+80, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if g < 6 {
		goto c
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bn) == 0) != 0 {
		goto c
	}
	if g|128 == 195 {
		goto c
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	bb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	E = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn9293(m, b+672, b+48, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
s:
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	G = 4691425075574865920
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	bf = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	Fn9233(m, l0, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
h:
	m.G0 = b + 2848
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto j
k:
	az = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aC
	Fn9290(m, b+2832, b+368, b+352)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aE
	goto l
e:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	Fn9290(m, b+736, b+288, b+272)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto h
m:
	if u == 0 {
		goto f
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aG
	V = Fn10003(m, b+304)
	a = m.M
	if V == 0 {
		goto f
	}
	goto e
n:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	goto h
g:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	Fn9869(m, b+736, b+224, b+208)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto o
b:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a0
	goto p
q:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	Fn9872(m, b+704, b+96)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto r
c:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = be
	goto s
}
func Fn6255(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aa, b, ab, ac, ad, q, e, r, ae, af, ag, ah, s, t, ai, aj int32
	var ak, al, i, u, am, an, ao, ap, aq, j, k, v, l, c, w, ar int32
	var as, x, at, au, av, aw, y, ax, ay, az, h, aA, aB, aC, aD, aE int32
	var d, aF, aG, z, aH, aI, A, aJ, aK, aL, B, aM, aN, aO, aP, aQ int64
	var n, aR, aS, aT, C, D, E, aU, F, aV, aW, aX, aY, aZ, o, a0 int64
	var a1, a2, G, H, I, a3, J, a4, a5, a6, a7, a8, p, K, L, N int64
	var a9, ba, bb, bc, f, bd, be, bf, bg, g, O, P, bh, bi, bj, bk int64
	var bl, bm, bn, Q, R, bo, S, bp, bq, br, bs, bt, T, U, bu, bv int64
	var bw, V, bx, W, by, X, bz, bA, Y, Z float64
	aa = m.G0
	b = aa - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ab-(b+672)) < 131073 {
		goto h
	}
	Fn8678(m, b+672)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	Fn10157(m, b+656, b+432, 149184, 4408152)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if z == 0 {
		goto i
	}
	if z != 7 {
		goto l
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(bw) == 0 {
		goto i
	}
l:
	q = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	r = Fn10106(m, q, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+r))) = q
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aI
	Fn10157(m, b+640, b+416, 149184, 4408224)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	V = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = V
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aL
	Fn9212(m, b+560, b+400, b+384)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = V
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	aM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aO
	Fn9899(m, b+560, b+368, b+352)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aQ
	Fn10157(m, b+560, b+336, 262352, 4408296)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aR
	if n == 0 {
		goto j
	}
	if n != 7 {
		goto m
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(bx) == 0 {
		goto j
	}
m:
	s = 0
	t = Fn10106(m, s, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+t))) = s
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	Fn10157(m, b+560, b+320, 262352, 4408368)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	W = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = W
	C = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = D
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aU
	Fn9212(m, b+560, b+304, b+288)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = W
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	aV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	Fn9899(m, b+560, b+272, b+256)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aZ
	Fn10157(m, b+560, b+240, 503448, 4408440)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a0
	if o == 0 {
		goto k
	}
	if o != 7 {
		goto n
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(by) == 0 {
		goto k
	}
n:
	i = 0
	u = Fn10106(m, i, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+u))) = i
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a2
	Fn10157(m, b+560, b+224, 503448, 4408512)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	X = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = X
	G = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = H
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	Fn9212(m, b+560, b+208, b+192)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = X
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	Fn9899(m, b+560, b+176, b+160)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a8
	Fn10157(m, b+560, b+144, 513840, 4408584)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	K = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = K
	N = p & 4294967295
	if N == 72 {
		j = 0
		goto o
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	Fn9115(m, b+624, b+128)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	Fn10116(m, b+112)
	a = m.M
	bz = *(*float64)(unsafe.Add(a, uint32(b)+624))
	j = base.I32_trunc_sat_f64_u(bz)
o:
	k = e + j
	bA = *(*float64)(unsafe.Add(a, uint32(b)+640))
	v = base.I32_trunc_sat_f64_u(bA)
	l = e + v
	c = i
p:
	if N != 72 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if w <= c {
		goto b
	}
	if uint32(w) <= uint32(c) {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(ar) <= uint32(c) {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int64)(unsafe.Add(a, uint32(e+as+c<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
d:
	R = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	bo = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bo
	if base.I32_wrap_i64(R) != 0 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(v)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	bp = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	Fn9424(m, b+592, b+48, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
s:
	h = c + 1
e:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bt
	Fn10157(m, b+560, b+32, 513840, 4408656)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	bu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	Fn9887(m, b+560, b+16, b)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		c = h
		goto p
	}
a:
	return
i:
	Fn10017(m, 42, 97192)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 97192)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 97192)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Q
	goto d
b:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if bj != 0 {
		goto t
	}
	if j == 0 {
		goto u
	}
t:
	Fn10117(m)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	Fn9116(m, b+560, b+64)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
u:
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	m.G0 = b + 2720
	return
q:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = be
	Fn9207(m, b+560, b+96)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bg
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(au) < 3 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(av) <= 2 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+aw)+16))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
g:
	P = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(P+-1) {
		goto w
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+448))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		h = c
		goto e
	}
	goto b
r:
	if f&4398046511104 != 0 {
		x = b + 560
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
f:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = O
	goto g
v:
	if g&4398046511104 != 0 {
		y = b + 448
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
w:
	if P == 0 {
		h = c
		goto e
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	ax = Fn10003(m, b+80)
	a = m.M
	if ax == 0 {
		h = c
		goto e
	}
	goto b
	goto b
}
func Fn6664(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, b, ah, ai, B, c, e, aj, f, q, ak, C, D, E, al, am int32
	var an, F, g, ao, h, r, ap, G, H, I, aq, ar, as, at, J, i int32
	var au, j, s, av, K, L, N, aw, ax, ay, az, O, k, aA, l, t int32
	var aB, P, Q, R, aC, aD, aE, aF, S, n, aG, o, u, aH, T, U int32
	var V, aI, aJ, aK, aL, aM int32
	var d, aN, aO, aP, aQ, W, X, aR, aS, p, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, Y, Z, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, v, w, aa, ab, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, x, y, ac, ad, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, z, A, ae, af, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS float64
	ag = m.G0
	b = ag - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ah-(b+624)) < 131073 {
		goto b
	}
	Fn8678(m, b+624)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	B = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN == 7 {
		goto i
	}
	e = B
j:
	if e == 0 {
		f = B
		goto k
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aj
k:
	if f == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[30])))
	if int32(uint32(q)>>16) != f {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	C = c + ak
	D = q & 65535
	E = D << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aO
	bK = *(*float64)(unsafe.Add(a, uint32(C+E+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bK
l:
	W = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aS
	Fn9881(m, b+608, b+416, b+400)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	aV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aW
	Fn9870(m, b+512, b+384, b+368, b+352)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aY
	F = 0
	bL = *(*float64)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aZ == 7 {
		goto m
	}
	g = F
n:
	if g == 0 {
		h = F
		goto o
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ao
o:
	if h == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[31])))
	if int32(uint32(r)>>16) != h {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	G = c + ap
	H = r & 65535
	I = H << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a0
	bM = *(*float64)(unsafe.Add(a, uint32(G+I+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bM
p:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	Fn9881(m, b+560, b+320, b+304)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if as == 0 {
		goto q
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a8
	Fn9166(m, b+544, b+288, 368, b+272, 3497424, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ba
	J = 0
	bN = *(*float64)(unsafe.Add(a, uint32(l1)))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bb == 7 {
		goto r
	}
	i = J
s:
	if i == 0 {
		j = J
		goto t
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = au
t:
	if j == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[32])))
	if int32(uint32(s)>>16) != j {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	K = c + av
	L = s & 65535
	N = L << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bc
	bO = *(*float64)(unsafe.Add(a, uint32(K+N+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bO
u:
	v = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = v
	aa = 4635400285215260672
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	Fn9870(m, b+528, b+240, b+224, b+208)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if ay == 0 {
		goto v
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bk
	Fn9166(m, b+512, b+192, 177168, b+176, 3497568, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bo
	O = 0
	bP = *(*float64)(unsafe.Add(a, uint32(l1)))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bp == 7 {
		goto w
	}
	k = O
x:
	if k == 0 {
		l = O
		goto y
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aA
y:
	if l == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[33])))
	if int32(uint32(t)>>16) != l {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	P = c + aB
	Q = t & 65535
	R = Q << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bq
	bQ = *(*float64)(unsafe.Add(a, uint32(P+R+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bQ
z:
	x = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ac
	ad = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	Fn9870(m, b+512, b+144, b+128, b+112)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bw
	aE = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if aE == 0 {
		goto A
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	Fn9166(m, b+512, b+96, 6328, b+80, 3497712, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	S = 0
	bR = *(*float64)(unsafe.Add(a, uint32(l1)))
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bB == 7 {
		goto B
	}
	n = S
C:
	if n == 0 {
		o = S
		goto D
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aG
D:
	if o == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[34])))
	if int32(uint32(u)>>16) != o {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	T = c + aH
	U = u & 65535
	V = U << 3
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bC
	bS = *(*float64)(unsafe.Add(a, uint32(T+V+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bS
h:
	z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	ae = 4682320844418973696
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		m.G0 = b + 2672
		return
	}
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(bJ)
	goto j
c:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aQ
	Fn9162(m, b+512, b+432, 244960, 3497280)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto l
m:
	g = base.I32_trunc_sat_f64_u(bL)
	goto n
d:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a2
	Fn9162(m, b+512, b+336, 305848, 3497352)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto p
A:
	Fn10017(m, 42, 96824)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	i = base.I32_trunc_sat_f64_u(bN)
	goto s
e:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	Fn9162(m, b+512, b+256, 305880, 3497496)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto u
w:
	k = base.I32_trunc_sat_f64_u(bP)
	goto x
f:
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	Fn9162(m, b+512, b+160, 305880, 3497640)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto z
B:
	n = base.I32_trunc_sat_f64_u(bR)
	goto C
g:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	Fn9162(m, b+512, b+64, 245008, 3497784)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn6785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ad, b, ae, af, ag, z, p, c, ah, A, ai, aj, e, ak, al, am int32
	var an, ao, ap, aq, ar int32
	var j, as, at, au, av, q, aw, ax, B, ay, az, aA, C, aB, k, D int64
	var E, aC, r, aD, l, F, G, H, aE, s, I, J, K, aF, t, L int64
	var N, O, aG, u, aH, aI, aJ, aK, aL, aM, aN, aO, aP, v, aQ, n int64
	var P, Q, R, aR, w, S, T, U, aS, x, V, W, X, Y, aT, y int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, Z, aa, o, ab, ac, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var f, bf, bg, bh, bi, d, bj, g, bk, h, i, bl float64
	ad = m.G0
	b = ad - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ae-(b+592)) < 131073 {
		goto h
	}
	Fn8678(m, b+592)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	ag = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if ag != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
o:
	as = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = av
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	z = 4
	Fn9120(m, b+544, z)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+544))
	c = p + base.I32_trunc_sat_f64_u(bf)
	bg = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bg
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = f
	ah = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681903579756232704
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(q)
	aw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aw)
	bh = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bh
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ax)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
	if A != 0 {
		goto p
	}
	ai = Fn10115(m, 185376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(ai)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	ay = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	Fn9394(m, b+496, b+304, 2171760, b+288)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
q:
	e = p + l1
	bi = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bi
	C = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	k = *(*int64)(unsafe.Add(a, uint32(b)+552))
	d = *(*float64)(unsafe.Add(a, uint32(b)+544))
	Fn10157(m, b+560, b+272, 104296, 2791968)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aC
	bj = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	Fn10157(m, b+496, b+256, 368, 2792040)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	aD = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aD
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	g = *(*float64)(unsafe.Add(a, uint32(b)+560))
	F = r + -1
	if 3 < uint64(F) {
		goto b
	}
	switch base.I32_wrap_i64(F) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	G = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(G) {
		goto s
	}
	H = G
t:
	s = H
i:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	I = k + -1
	if 3 < uint64(I) {
		goto c
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	J = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(J) {
		goto v
	}
	K = J
w:
	t = K
j:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674354320
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	L = q + -1
	if 3 < uint64(L) {
		goto d
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	N = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(N) {
		goto y
	}
	O = N
z:
	u = O
k:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	aH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	Fn9895(m, b+496, b+240, b+224, b+208, 5, b+424)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aN
	bk = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bk
	aO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	Fn10157(m, b+496, b+192, 146384, 2792112)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aQ
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+560))
	P = v + -1
	if 3 < uint64(P) {
		goto e
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto A
	}
	Q = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(Q) {
		goto B
	}
	R = Q
C:
	w = R
l:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	S = k + -1
	if 3 < uint64(S) {
		goto f
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto D
	}
	T = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(T) {
		goto E
	}
	U = T
F:
	x = U
m:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674208304
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	W = V + -1
	if 3 < uint64(W) {
		goto g
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto G
	}
	X = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(X) {
		goto H
	}
	Y = X
I:
	y = Y
n:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	aU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	Fn9895(m, b+496, b+176, b+160, b+144, 5, b+352)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a0
	bl = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bl
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	Fn10157(m, b+496, b+128, 164736, 2792184)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aa
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	ac = 4684900298697736192
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	Fn9924(m, b+496, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == 0 {
		goto J
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn10004(m, l0, b+16, b)
	a = m.M
K:
	m.G0 = b + 2640
	return
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto q
b:
	s = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
r:
	if base.F64_ge(g, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	aE = Fn9997(m, g)
	a = m.M
	s = aE
	goto i
s:
	H = 9221120237041090560
	goto t
c:
	t = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
u:
	if base.F64_ge(d, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	aF = Fn9997(m, d)
	a = m.M
	t = aF
	goto j
v:
	K = 9221120237041090560
	goto w
d:
	u = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
x:
	if base.F64_ge(f, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	aG = Fn9997(m, f)
	a = m.M
	u = aG
	goto k
y:
	O = 9221120237041090560
	goto z
e:
	w = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
A:
	if base.F64_ge(h, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	aR = Fn9997(m, h)
	a = m.M
	w = aR
	goto l
B:
	R = 9221120237041090560
	goto C
f:
	x = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto m
D:
	if base.F64_ge(d, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto f
	}
P:
	aS = Fn9997(m, d)
	a = m.M
	x = aS
	goto m
E:
	U = 9221120237041090560
	goto F
g:
	y = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
G:
	if base.F64_ge(i, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
Q:
	aT = Fn9997(m, i)
	a = m.M
	y = aT
	goto n
H:
	Y = 9221120237041090560
	goto I
J:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	goto K
}
func Fn6886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ad, b, ae, af, ag, z, p, c, ah, A, ai, aj, e, ak, al, am int32
	var an, ao, ap, aq, ar int32
	var j, as, at, au, av, q, aw, ax, B, ay, az, aA, C, aB, k, D int64
	var E, aC, r, aD, l, F, G, H, aE, s, I, J, K, aF, t, L int64
	var N, O, aG, u, aH, aI, aJ, aK, aL, aM, aN, aO, aP, v, aQ, n int64
	var P, Q, R, aR, w, S, T, U, aS, x, V, W, X, Y, aT, y int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, Z, aa, o, ab, ac, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var f, bf, bg, bh, bi, d, bj, g, bk, h, i, bl float64
	ad = m.G0
	b = ad - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ae-(b+592)) < 131073 {
		goto h
	}
	Fn8678(m, b+592)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	ag = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if ag != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
o:
	as = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = av
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	z = 4
	Fn9120(m, b+544, z)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+544))
	c = p + base.I32_trunc_sat_f64_u(bf)
	bg = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bg
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = f
	ah = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682255423477121024
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(q)
	aw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aw)
	bh = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bh
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ax)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	if A != 0 {
		goto p
	}
	ai = Fn10115(m, 192464)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(ai)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	ay = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	Fn9394(m, b+496, b+304, 2178672, b+288)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
q:
	e = p + l1
	bi = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bi
	C = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	k = *(*int64)(unsafe.Add(a, uint32(b)+552))
	d = *(*float64)(unsafe.Add(a, uint32(b)+544))
	Fn10157(m, b+560, b+272, 109416, 2820192)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aC
	bj = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	Fn10157(m, b+496, b+256, 132312, 2820264)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	aD = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aD
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	g = *(*float64)(unsafe.Add(a, uint32(b)+560))
	F = r + -1
	if 3 < uint64(F) {
		goto b
	}
	switch base.I32_wrap_i64(F) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	G = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(G) {
		goto s
	}
	H = G
t:
	s = H
i:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	I = k + -1
	if 3 < uint64(I) {
		goto c
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	J = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(J) {
		goto v
	}
	K = J
w:
	t = K
j:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674222376
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	L = q + -1
	if 3 < uint64(L) {
		goto d
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	N = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(N) {
		goto y
	}
	O = N
z:
	u = O
k:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	aH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	Fn9895(m, b+496, b+240, b+224, b+208, 5, b+424)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aN
	bk = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bk
	aO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	Fn10157(m, b+496, b+192, 156064, 2820336)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aQ
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+560))
	P = v + -1
	if 3 < uint64(P) {
		goto e
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto A
	}
	Q = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(Q) {
		goto B
	}
	R = Q
C:
	w = R
l:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	S = k + -1
	if 3 < uint64(S) {
		goto f
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto D
	}
	T = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(T) {
		goto E
	}
	U = T
F:
	x = U
m:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674198624
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	W = V + -1
	if 3 < uint64(W) {
		goto g
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto G
	}
	X = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(X) {
		goto H
	}
	Y = X
I:
	y = Y
n:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	aU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	Fn9895(m, b+496, b+176, b+160, b+144, 5, b+352)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a0
	bl = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bl
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	Fn10157(m, b+496, b+128, 128088, 2820408)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aa
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	ac = 4683538553546735616
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	Fn9924(m, b+496, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == 0 {
		goto J
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn10004(m, l0, b+16, b)
	a = m.M
K:
	m.G0 = b + 2640
	return
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto q
b:
	s = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
r:
	if base.F64_ge(g, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	aE = Fn9997(m, g)
	a = m.M
	s = aE
	goto i
s:
	H = 9221120237041090560
	goto t
c:
	t = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
u:
	if base.F64_ge(d, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	aF = Fn9997(m, d)
	a = m.M
	t = aF
	goto j
v:
	K = 9221120237041090560
	goto w
d:
	u = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
x:
	if base.F64_ge(f, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	aG = Fn9997(m, f)
	a = m.M
	u = aG
	goto k
y:
	O = 9221120237041090560
	goto z
e:
	w = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
A:
	if base.F64_ge(h, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	aR = Fn9997(m, h)
	a = m.M
	w = aR
	goto l
B:
	R = 9221120237041090560
	goto C
f:
	x = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto m
D:
	if base.F64_ge(d, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto f
	}
P:
	aS = Fn9997(m, d)
	a = m.M
	x = aS
	goto m
E:
	U = 9221120237041090560
	goto F
g:
	y = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
G:
	if base.F64_ge(i, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
Q:
	aT = Fn9997(m, i)
	a = m.M
	y = aT
	goto n
H:
	Y = 9221120237041090560
	goto I
J:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	goto K
}
func Fn6919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, E, F, G, H, I, J, K, L, N, O, l, f int32
	var e, P, Q, n, R, S, o, T, p, U, V, q, d, W, r, X int32
	var Y, Z, aa, ab, ac, h, i, s, t, ad, ae, af, g, ag int32
	var c, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, ax, ay, u, az, v, aA, aB, aC, aD, aE, aF, aG, aH, aI, w int64
	var aJ, aK, aL, aM, aN, aO, j, x, y, aP, aQ, aR, k, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, z, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, A, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE float64
	B = m.G0
	b = B - 2848
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+736)) < 131073 {
		goto d
	}
	Fn8678(m, b+736)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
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
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ai
	Fn10157(m, b+720, b+496, 139696, 4548048)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ak
	F = Fn10129(m, b+480, 594400, 9)
	a = m.M
	if F == 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = am
	Fn10157(m, b+704, b+464, 594416, 4548120)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ao
	Fn10157(m, b+688, b+448, 183536, 4548192)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aq
	Fn10157(m, b+672, b+432, 368, 4548264)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if J != 7 {
		goto b
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(bu) != 0 {
		goto b
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = as
	Fn10157(m, b+2832, b+416, 594416, 4548336)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = au
	g = b + 704
c:
	bs = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	m.G0 = b + 2848
	return
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	Fn10157(m, b+2832, b+400, 128032, 4548480)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = u
	az = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = az
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	bv = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aB
	Fn10157(m, b+2832, b+384, 593608, 4548408)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aE
	Fn9870(m, b+2816, b+368, b+352, b+336)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	l = 5
	Fn9120(m, b+2816, l)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	e = f + base.I32_trunc_sat_f64_u(bx)
	P = 707
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(P)
	Q = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bw
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4693342142817370112
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = bv
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	if n != 0 {
		goto f
	}
	R = Fn10115(m, 594432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(R)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aL
	Fn9394(m, b+2784, b+320, 2348088, b+304)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aO
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j
	if j == 0 {
		goto e
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+720))
	o = base.I32_trunc_sat_f64_u(by)
	if j != 7 {
		goto h
	}
	if o == 0 {
		goto e
	}
h:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = x
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	Fn3492(m, b+2832, l1, b+288)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(l1)
	p = f + l1
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(p)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aR
	bz = *(*float64)(unsafe.Add(a, uint32(p)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bz
	Fn9120(m, b+640, 2)
	a = m.M
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	aS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	Fn9876(m, b+2832, b+272, b+256, b+240, b+224)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	bB = *(*float64)(unsafe.Add(a, uint32(l3)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a1
	Fn10157(m, b+2832, b+208, 128032, 4548624)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	q = 5
	Fn9120(m, b+624, q)
	a = m.M
	bD = *(*float64)(unsafe.Add(a, uint32(b)+624))
	d = f + base.I32_trunc_sat_f64_u(bD)
	bE = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bE
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	W = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(a2)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bA
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bB
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = bC
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	if r != 0 {
		goto i
	}
	X = Fn10115(m, 594664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(X)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	Fn9394(m, b+2832, b+192, 2348304, b+176)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
j:
	if base.I32_wrap_i64(j) != 72 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f+o)+12))
	if Z == 0 {
		goto l
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	Fn10157(m, b+608, b+96, 111680, 4548696)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	Fn9870(m, b+2832, b+80, b+64, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = b + 656
	goto c
f:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(n)
	goto g
i:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(r)
	goto j
k:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bl
	Fn10157(m, b+592, b+160, 111680, 6259704)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bo
	Fn9870(m, b+2832, b+144, b+128, b+112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = b + 656
	goto c
l:
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	h = Fn10049(m, ac, 72)
	a = m.M
	i = f + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	s = 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + s
	t = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	bf = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	Fn10109(m, h, t, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(h)
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	Fn9301(m, b+2832, b+s, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = b + 656
	goto c
}
func Fn6945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var aw, b, ax, ay, z, c, l, az, n, q, aA, A, B, C, aB, D int32
	var o, aC, p, r, aD, E, F, G, aE, aF, aG, aH, aI, H, aJ, aK int32
	var aL, aM, aN int32
	var d, aO, aP, aQ, aR, aS, aT, I, J, aU, aV, aW, aX, K, L, aY int64
	var aZ, a0, a1, N, a2, a3, a4, a5, a6, a7, O, a8, a9, ba, P, Q int64
	var bb, bc, bd, be, R, S, T, U, V, bf, s, W, X, Y, Z, bg int64
	var t, aa, ab, ac, ad, bh, u, ae, af, ag, ah, bi, v, ai, aj, ak int64
	var al, bj, w, am, an, ao, ap, bk, x, aq, ar, as, at, bl, y, bm int64
	var bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, au, av, bw, e, f, g, h, i, j, k float64
	aw = m.G0
	b = aw - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ax-(b+464)) < 131073 {
		goto j
	}
	Fn8678(m, b+464)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aP
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 7 {
		goto u
	}
	l = z
v:
	if l == 0 {
		n = z
		goto w
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = az
w:
	if n == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[39])))
	if int32(uint32(q)>>16) != n {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	A = c + aA
	B = q & 65535
	C = B << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	bt = *(*float64)(unsafe.Add(a, uint32(A+C+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bt
x:
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	D = 0
	bu = *(*float64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU == 7 {
		goto y
	}
	o = D
z:
	if o == 0 {
		p = D
		goto A
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aC
A:
	if p == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[40])))
	if int32(uint32(r)>>16) != p {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	E = c + aD
	F = r & 65535
	G = F << 3
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aV
	bv = *(*float64)(unsafe.Add(a, uint32(E+G+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bv
B:
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = L
	aY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	Fn9870(m, b+448, b+216, b+200, b+184)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(N+-1) {
		goto C
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+448))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto m
	}
b:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	H = c + l1
	bw = *(*float64)(unsafe.Add(a, uint32(H)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bw
	O = int64(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	Fn10157(m, b+400, b+120, 376, 3593112)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	Fn8763(m, b+352, b+104)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	Q = 4688381489950228480
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	bb = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	Fn9218(m, b+384, b+88, b+72, b+56)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	T = S + -1
	if 3 < uint64(T) {
		goto c
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto D
	}
	U = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(U) {
		goto E
	}
	V = U
F:
	s = V
n:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	X = W + -1
	if 3 < uint64(X) {
		goto d
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto G
	}
	Y = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(Y) {
		goto H
	}
	Z = Y
I:
	t = Z
o:
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ab = aa + -1
	if 3 < uint64(ab) {
		goto e
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto J
	}
	ac = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ac) {
		goto K
	}
	ad = ac
L:
	u = ad
p:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	h = *(*float64)(unsafe.Add(a, uint32(l6)))
	ae = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	af = ae + -1
	if 3 < uint64(af) {
		goto f
	}
	switch base.I32_wrap_i64(af) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto M
	}
	ag = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ag) {
		goto N
	}
	ah = ag
O:
	v = ah
q:
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	i = *(*float64)(unsafe.Add(a, uint32(l7)))
	ai = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	aj = ai + -1
	if 3 < uint64(aj) {
		goto g
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto P
	}
	ak = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ak) {
		goto Q
	}
	al = ak
R:
	w = al
r:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	j = *(*float64)(unsafe.Add(a, uint32(l8)))
	am = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	an = am + -1
	if 3 < uint64(an) {
		goto h
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto S
	}
	ao = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ao) {
		goto T
	}
	ap = ao
U:
	x = ap
s:
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = x
	k = *(*float64)(unsafe.Add(a, uint32(l9)))
	aq = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	ar = aq + -1
	if 3 < uint64(ar) {
		goto i
	}
	switch base.I32_wrap_i64(ar) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto V
	}
	as = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(as) {
		goto W
	}
	at = as
X:
	y = at
t:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	bn = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	Fn9895(m, l0, b+40, b+24, b+8, 7, b+264)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		m.G0 = b + 2512
		return
	}
a:
	return
u:
	l = base.I32_trunc_sat_f64_u(bs)
	goto v
k:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	Fn9162(m, b+368, b+248, 305904, 3592896)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto x
y:
	o = base.I32_trunc_sat_f64_u(bu)
	goto z
l:
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	Fn9162(m, b+368, b+232, 304280, 3592968)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto B
Y:
	Fn10017(m, 42, 96824)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH == 0 {
		goto Y
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	Fn9166(m, b+432, b+152, 127936, b+136, 3593040, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
C:
	if N == 0 {
		goto b
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	aG = Fn10003(m, b+168)
	a = m.M
	if aG == 0 {
		goto b
	}
	goto m
c:
	s = S<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto n
D:
	if base.F64_ge(e, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
Z:
	bf = Fn9997(m, e)
	a = m.M
	s = bf
	goto n
E:
	V = 9221120237041090560
	goto F
d:
	t = W<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto o
G:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
aa:
	bg = Fn9997(m, f)
	a = m.M
	t = bg
	goto o
H:
	Z = 9221120237041090560
	goto I
e:
	u = aa<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto p
J:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
ab:
	bh = Fn9997(m, g)
	a = m.M
	u = bh
	goto p
K:
	ad = 9221120237041090560
	goto L
f:
	v = ae<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto q
M:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto f
	}
ac:
	bi = Fn9997(m, h)
	a = m.M
	v = bi
	goto q
N:
	ah = 9221120237041090560
	goto O
g:
	w = ai<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto r
P:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
ad:
	bj = Fn9997(m, i)
	a = m.M
	w = bj
	goto r
Q:
	al = 9221120237041090560
	goto R
h:
	x = am<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto s
S:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto h
	}
ae:
	bk = Fn9997(m, j)
	a = m.M
	x = bk
	goto s
T:
	ap = 9221120237041090560
	goto U
i:
	y = aq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto t
V:
	if base.F64_ge(k, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto i
	}
af:
	bl = Fn9997(m, k)
	a = m.M
	y = bl
	goto t
W:
	at = 9221120237041090560
	goto X
}
func Fn7528(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aL, b, aM, aN, N, c, d, k, aO, l, t, aP, O, P, Q, aQ int32
	var aR, u, v, R, e, aS, n, w, aT, S, T, U, V, aU, x, y int32
	var W, f, aV, o, z, aW, X, Y, Z, aa, aX, A, B, ab, g, aY int32
	var p, C, aZ, ac, ad, ae, af, a0, D, E, ag, h, a1, q, F, a2 int32
	var ah, ai, aj, ak, a3, G, H, al, i, a4, r, I, a5, am, an, ao int32
	var ap, a6, J, K, aq, j, a7, s, L, a8, ar, as, at, au, a9, ba int32
	var bb, bc, bd, be, bf, bg int32
	var av, bh, bi, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH float64
	var aI, bj, bk, bl, bm, aJ, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, aK int64
	aL = m.G0
	b = aL - 2432
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aM-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
c:
	N = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	av = *(*float64)(unsafe.Add(a, uint32(d)+120))
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = av
	if aI == 7 {
		goto p
	}
	k = N
q:
	if k == 0 {
		l = N
		goto r
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aO
r:
	if l == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[41])))
	if int32(uint32(t)>>16) != l {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	O = c + aP
	P = t & 65535
	Q = P << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bj
	bh = *(*float64)(unsafe.Add(a, uint32(O+Q+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = bh
s:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	bi = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = bi
	if base.I32_wrap_i64(aJ) == 0 {
		goto t
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = br
	Fn9166(m, b+2416, b+208, 263216, b+192, 3089184, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if u == 0 {
		goto u
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	aw = *(*float64)(unsafe.Add(a, uint32(d)+24))
	ax = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = base.I64_extend_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(v) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = aw
	R = 0
	if u == 7 {
		goto v
	}
	e = R
w:
	if e == 0 {
		n = R
		goto x
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	n = aS
x:
	if n == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[42])))
	if int32(uint32(w)>>16) != n {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	S = c + aT
	T = w & 65535
	U = 3
	V = T << (uint(U) % 32)
	*(*float64)(unsafe.Add(a, uint32(S+V+w&65528)+8)) = aw
	*(*uint8)(unsafe.Add(a, uint32(S+T+V&524224))) = uint8(v)
	if uint32(v&255) < uint32(U) {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if x == 0 {
		goto y
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	ay = *(*float64)(unsafe.Add(a, uint32(d)+40))
	az = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = base.I64_extend_i32_u(x)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(y) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = ay
	W = 0
	if x == 7 {
		goto z
	}
	f = W
A:
	if f == 0 {
		o = W
		goto B
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	o = aV
B:
	if o == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[43])))
	if int32(uint32(z)>>16) != o {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	X = c + aW
	Y = z & 65535
	Z = 3
	aa = Y << (uint(Z) % 32)
	*(*float64)(unsafe.Add(a, uint32(X+aa+z&65528)+8)) = ay
	*(*uint8)(unsafe.Add(a, uint32(X+Y+aa&524224))) = uint8(y)
	if uint32(y&255) < uint32(Z) {
		goto h
	}
	Fn10056(m, f)
	a = m.M
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if A == 0 {
		goto C
	}
	aA = *(*float64)(unsafe.Add(a, uint32(d)+56))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = base.I64_extend_i32_u(B) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = aA
	aB = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(A)
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = aB
	ab = 0
	if A == 7 {
		goto D
	}
	g = ab
E:
	if g == 0 {
		p = ab
		goto F
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	p = aY
F:
	if p == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[44])))
	if int32(uint32(C)>>16) != p {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ac = c + aZ
	ad = C & 65535
	ae = 3
	af = ad << (uint(ae) % 32)
	*(*float64)(unsafe.Add(a, uint32(ac+af+C&65528)+8)) = aA
	*(*uint8)(unsafe.Add(a, uint32(ac+ad+af&524224))) = uint8(B)
	if uint32(B&255) < uint32(ae) {
		goto j
	}
	Fn10056(m, g)
	a = m.M
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if D == 0 {
		goto G
	}
	aC = *(*float64)(unsafe.Add(a, uint32(d)+72))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = base.I64_extend_i32_u(E) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = aC
	aD = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(D)
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = aD
	ag = 0
	if D == 7 {
		goto H
	}
	h = ag
I:
	if h == 0 {
		q = ag
		goto J
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	q = a1
J:
	if q == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[45])))
	if int32(uint32(F)>>16) != q {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	ah = c + a2
	ai = F & 65535
	aj = 3
	ak = ai << (uint(aj) % 32)
	*(*float64)(unsafe.Add(a, uint32(ah+ak+F&65528)+8)) = aC
	*(*uint8)(unsafe.Add(a, uint32(ah+ai+ak&524224))) = uint8(E)
	if uint32(E&255) < uint32(aj) {
		goto l
	}
	Fn10056(m, h)
	a = m.M
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if G == 0 {
		goto K
	}
	aE = *(*float64)(unsafe.Add(a, uint32(d)+88))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = base.I64_extend_i32_u(H) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = aE
	aF = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = aF
	al = 0
	if G == 7 {
		goto L
	}
	i = al
M:
	if i == 0 {
		r = al
		goto N
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	r = a4
N:
	if r == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[46])))
	if int32(uint32(I)>>16) != r {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	am = c + a5
	an = I & 65535
	ao = 3
	ap = an << (uint(ao) % 32)
	*(*float64)(unsafe.Add(a, uint32(am+ap+I&65528)+8)) = aE
	*(*uint8)(unsafe.Add(a, uint32(am+an+ap&524224))) = uint8(H)
	if uint32(H&255) < uint32(ao) {
		goto n
	}
	Fn10056(m, i)
	a = m.M
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if J == 0 {
		goto O
	}
	aG = *(*float64)(unsafe.Add(a, uint32(d)+104))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = base.I64_extend_i32_u(K) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = aG
	aH = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(J)
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = aH
	aq = 0
	if J == 7 {
		goto P
	}
	j = aq
Q:
	if j == 0 {
		s = aq
		goto R
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	s = a7
R:
	if s == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[47])))
	if int32(uint32(L)>>16) != s {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ar = c + a8
	as = L & 65535
	at = 3
	au = as << (uint(at) % 32)
	*(*float64)(unsafe.Add(a, uint32(ar+au+L&65528)+8)) = aG
	*(*uint8)(unsafe.Add(a, uint32(ar+as+au&524224))) = uint8(K)
	if uint32(K&255) < uint32(at) {
		goto b
	}
	Fn10056(m, j)
	a = m.M
b:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	m.G0 = b + 2432
	return
a:
	return
p:
	k = base.I32_trunc_sat_f64_u(av)
	goto q
d:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bl
	Fn9162(m, b+2384, b+224, 245536, 3089112)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto s
O:
	Fn10017(m, 42, 96824)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn10017(m, 42, 96824)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 96824)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 96824)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn10017(m, 42, 96824)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 96824)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	e = base.I32_trunc_sat_f64_u(ax)
	goto w
e:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bv
	Fn9166(m, b+2416, b+176, 268880, b+160, 3089256, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto f
z:
	f = base.I32_trunc_sat_f64_u(az)
	goto A
g:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bz
	Fn9166(m, b+2416, b+144, 261352, b+128, 3089328, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto h
D:
	g = base.I32_trunc_sat_f64_u(aB)
	goto E
i:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	Fn9166(m, b+2416, b+112, 268120, b+96, 3089400, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
H:
	h = base.I32_trunc_sat_f64_u(aD)
	goto I
k:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	Fn9166(m, b+2416, b+80, 268136, b+64, 3089472, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto l
L:
	i = base.I32_trunc_sat_f64_u(aF)
	goto M
m:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	Fn9166(m, b+2416, b+48, 245368, b+32, 3089544, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto n
P:
	j = base.I32_trunc_sat_f64_u(aH)
	goto Q
o:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	Fn9166(m, b+2416, b+16, 268152, b, 3089616, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, z, c, e, aq, f, p, ar, A, B, C, as, at int32
	var au, av, aw, D, g, ax, h, q, ay, E, F, G, az, aA, aB, H int32
	var i, aC, j, r, aD, I, J, K, aE, aF, aG, aH, aI, L, k, aJ int32
	var l, s, aK, N, O, P, aL, aM, Q, n, aN, o, t, aO, R, S int32
	var T, aP, aQ, aR int32
	var d, aS, aT, aU, aV, u, aW, aX, aY, aZ, a0, a1, a2, a3, a4, U int64
	var a5, a6, a7, a8, a9, ba, V, W, X, Y, bb, bc, bd, be, Z, aa int64
	var bf, bg, bh, bi, ab, bj, bk, ac, bl, bm, bn, bo, bp, bq, v, w int64
	var ad, ae, br, bs, bt, bu, bv, bw, x, y, af, ag, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, ah, ai, bK, bL, bM, bN, aj, ak, al, am, bO, bP, bQ float64
	var bR float64
	an = m.G0
	b = an - 2576
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ao-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = *(*float64)(unsafe.Add(a, uint32(l2)))
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aS == 7 {
		goto p
	}
	e = z
q:
	if e == 0 {
		f = z
		goto r
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aq
r:
	if f == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[48])))
	if int32(uint32(p)>>16) != f {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	A = c + ar
	B = p & 65535
	C = B << 3
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aT
	bI = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = bI
s:
	u = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = u
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	if u == 0 {
		goto e
	}
	if u != 7 {
		goto t
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(bJ) == 0 {
		goto e
	}
t:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aY
	Fn10157(m, b+464, b+368, 262944, 3359328)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a2
	Fn10157(m, b+448, b+352, 97528, 3359400)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a4
	Fn7715(m, b+2560, b+336)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if 1 < uint64(U+-1) {
		goto u
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto f
	}
g:
	H = 0
	bM = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bb == 7 {
		goto v
	}
	i = H
w:
	if i == 0 {
		j = H
		goto x
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aC
x:
	if j == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[49])))
	if int32(uint32(r)>>16) != j {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	I = c + aD
	J = r & 65535
	K = J << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bc
	bN = *(*float64)(unsafe.Add(a, uint32(I+K+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = bN
y:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bg
	Fn9881(m, b+2560, b+256, b+240)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
z:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	Fn7714(m, b+432, b+224)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(ab+-1) {
		goto A
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l3)))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto i
	}
j:
	Q = 0
	bQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bt == 7 {
		goto B
	}
	n = Q
C:
	if n == 0 {
		o = Q
		goto D
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aN
D:
	if o == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[50])))
	if int32(uint32(t)>>16) != o {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	R = c + aO
	S = t & 65535
	T = S << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bu
	bR = *(*float64)(unsafe.Add(a, uint32(R+T+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = bR
l:
	x = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	af = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	Fn9924(m, b+2560, b+96, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	Fn9907(m, b+2560, b)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		m.G0 = b + 2576
		return
	}
a:
	return
p:
	e = base.I32_trunc_sat_f64_u(bH)
	goto q
d:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aV
	Fn9162(m, b+2560, b+384, 245536, 3359256)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto s
e:
	Fn10017(m, 42, 96968)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	D = 0
	bK = *(*float64)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 7 {
		goto E
	}
	g = D
F:
	if g == 0 {
		h = D
		goto G
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ax
G:
	if h == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[51])))
	if int32(uint32(q)>>16) != h {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	E = c + ay
	F = q & 65535
	G = F << 3
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = a8
	bL = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = bL
H:
	V = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	Fn10157(m, b+2560, b+288, 3152, 3359544)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto z
u:
	if U == 0 {
		goto g
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a6
	aw = Fn10003(m, b+320)
	a = m.M
	if aw == 0 {
		goto g
	}
	goto f
E:
	g = base.I32_trunc_sat_f64_u(bK)
	goto F
m:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	Fn9162(m, b+2560, b+304, 245536, 3359472)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto H
v:
	i = base.I32_trunc_sat_f64_u(bM)
	goto w
h:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = be
	Fn9162(m, b+2560, b+272, 227976, 3359616)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto y
i:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(ac+-1) {
		goto I
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+432))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto n
	}
	goto b
A:
	if ab == 0 {
		goto j
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	aH = Fn10003(m, b+208)
	a = m.M
	if aH == 0 {
		goto j
	}
	goto i
n:
	L = 0
	bO = *(*float64)(unsafe.Add(a, uint32(l2)))
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bn == 7 {
		goto J
	}
	k = L
K:
	if k == 0 {
		l = L
		goto L
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aJ
L:
	if l == 0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[52])))
	if int32(uint32(s)>>16) != l {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	N = c + aK
	O = s & 65535
	P = O << 3
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bo
	bP = *(*float64)(unsafe.Add(a, uint32(N+P+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = bP
M:
	v = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	ad = 4638883538052055040
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ad
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	Fn9870(m, b+2560, b+160, b+144, b+128)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
I:
	if ac == 0 {
		goto b
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bm
	aI = Fn10003(m, b+192)
	a = m.M
	if aI == 0 {
		goto b
	}
	goto n
J:
	k = base.I32_trunc_sat_f64_u(bO)
	goto K
o:
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bq
	Fn9162(m, b+2560, b+176, 265264, 3359688)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto M
B:
	n = base.I32_trunc_sat_f64_u(bQ)
	goto C
k:
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	Fn9162(m, b+2560, b+112, 280808, 3359760)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn8027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var H, a, I, J, K, h, L, N, O, P, i, Q, R, S, j, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var k, ak, al, am, an, ao, ap, aq, ar int32
	var c, l, as, at, d, au, av, aw, ax, ay, n, az, aA, aB, e, aC int64
	var aD, aE, aF, o, p, aG, aH, aI, aJ, f, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, q, aS, aT, r, s, aU, aV, aW, aX, aY, aZ, t, u, v int64
	var w, a0, a1, a2, a3, g, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, x, bg, bh, bi, y, z, bj, bk, bl, bm, A, B, bn, bo int64
	var bp, bq, br, bs, bt, bu, C int64
	var bv, bw, D, E, bx, F, G, by float64
	H = m.G0
	a = H - 2864
	m.G0 = a
	if 33030144 <= uint32(a+816) {
		goto f
	}
	I = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(I-(a+816)) < 131073 {
		goto f
	}
	Fn8678(m, a+816)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	c = 0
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
	l = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if l == c {
		goto g
	}
	if l != 7 {
		goto k
	}
	bv = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bv) == 0 {
		goto g
	}
k:
	as = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = as
	at = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = at
	Fn10157(m, a+784, a+544, 146936, 3642864)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = d
	au = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = au
	if d == 0 {
		goto b
	}
	bw = *(*float64)(unsafe.Add(b, uint32(a)+800))
	h = base.I32_trunc_sat_f64_u(bw)
	if d != 7 {
		goto l
	}
	if h == 0 {
		goto b
	}
l:
	if base.I32_wrap_i64(d) != 72 {
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = 1
	L = *(*int32)(unsafe.Add(b, _consts[0]))
	N = *(*int32)(unsafe.Add(b, uint32(L+h)))
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_convert_i32_u(N)
n:
	n = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if 1 < uint64(n+-1) {
		goto o
	}
	D = *(*float64)(unsafe.Add(b, uint32(a)+784))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto h
	}
b:
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = 37
	aj = *(*int32)(unsafe.Add(b, _consts[0]))
	k = aj + l1
	by = *(*float64)(unsafe.Add(b, uint32(k)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = by
	x = int64(*(*uint8)(unsafe.Add(b, uint32(k)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = x
	bg = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bg
	Fn10157(m, a+752, a+144, 376, 3643224)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bi
	Fn8763(m, a+576, a+128)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = y
	z = 4688823218746687488
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = y
	bj = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bm
	Fn9218(m, a+640, a+112, a+96, a+80)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = A
	bn = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bq
	Fn9870(m, a+640, a+64, a+48, a+32)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if ao == 0 {
		goto p
	}
	br = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a))) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bu
	Fn9166(m, a+640, a+16, 146936, a, 3643296, 1)
	b = m.M
	ap = m.ExcPending
	if ap == 0 {
		C = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = C
		*(*int64)(unsafe.Add(b, uint32(l0))) = C
		m.G0 = a + 2864
		return
	}
a:
	return
p:
	Fn10017(m, 42, 96824)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = *(*int32)(unsafe.Add(b, uint32(a)+792))
	if ah == 0 {
		goto q
	}
	ba = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bd
	Fn9166(m, a+640, a+176, 146936, a+160, 3643152, 1)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bf
	goto b
i:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = a9
	goto c
d:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = g
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = g
	Fn9052(m, a+688, a+400, a+384, a+368)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto i
j:
	Fn10017(m, 42, 97192)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96968)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	av = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aw
	Fn9872(m, a+640, a+528)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ay
	goto n
h:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aB
	e = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = e
	aC = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aD
	if e == 0 {
		goto j
	}
	bx = *(*float64)(unsafe.Add(b, uint32(a)+768))
	i = base.I32_trunc_sat_f64_u(bx)
	if e != 7 {
		goto r
	}
	if i == 0 {
		goto j
	}
r:
	Q = 0
	R = *(*int32)(unsafe.Add(b, _consts[12]))
	S = Fn10113(m, R+2486, Q)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(S)
	j = base.I32_wrap_i64(e)
	if j == 81 {
		goto s
	}
	if j != 72 {
		goto t
	}
	T = 0
	U = *(*int32)(unsafe.Add(b, _consts[0]))
	V = *(*int32)(unsafe.Add(b, uint32(U+i)+12))
	if V == T {
		goto u
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aF
	Fn10157(m, a+704, a+352, 129848, 3643080)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = o
	aG = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aJ
	Fn9870(m, a+720, a+336, a+320, a+304)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
v:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aP
	goto c
o:
	if n == 0 {
		goto b
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aA
	P = Fn10003(m, a+512)
	b = m.M
	if P == 0 {
		goto b
	}
	goto h
t:
	t = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = t
	Fn10157(m, a+672, a+240, 129848, 6209304)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = v
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = a3
	Fn9870(m, a+736, a+224, a+208, a+192)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
s:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aR
	Fn8778(m, a+608, a+496)
	b = m.M
	q = *(*int64)(unsafe.Add(b, uint32(a)+616))
	if 1 < uint64(q+-1) {
		goto w
	}
	F = *(*float64)(unsafe.Add(b, uint32(a)+608))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto e
	}
	goto d
u:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = f
	aK = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	Fn8724(m, a+720, a+288, a+272, a+256)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto v
e:
	r = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = r
	Fn10157(m, a+656, a+464, 129848, 6209232)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aZ
	Fn9870(m, a+688, a+448, a+432, a+416)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto i
w:
	if q == 0 {
		goto d
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aT
	Z = Fn10003(m, a+480)
	b = m.M
	if Z == 0 {
		goto d
	}
	goto e
	goto e
}
func Fn8642(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aq, b, ar, as, B, e, f, l, at, n, v, au, C, D, E, av int32
	var F, aw, o, ax, ay, p, az, aA, aB, q, aC, aD, g, r, aE, d int32
	var G, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var c, aN, aO, aP, aQ, aR, aS, w, H, I, s, aT, aU, aV, aW, J int64
	var t, K, L, aX, aY, aZ, a0, N, O, P, Q, a1, a2, R, u, S int64
	var T, a3, a4, a5, a6, U, V, W, X, a7, a8, a9, ba, Y, bb, bc int64
	var bd, be, Z, bf, bg, bh, bi, bj, bk, bl, bm, aa, ab, ac, bn, x int64
	var ad, ae, af, bo, y, ag, ah, ai, bp, z, aj, ak, al, bq, A, am int64
	var an, br, bs int64
	var bt, bu, h, bv, bw, i, bx, by, j, bz, bA, k, bB, ao, ap float64
	aq = m.G0
	b = aq - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ar-(b+784)) < 131073 {
		goto f
	}
	Fn8678(m, b+784)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
f:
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
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	B = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	bt = *(*float64)(unsafe.Add(a, uint32(f)+8))
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bt
	bu = *(*float64)(unsafe.Add(a, uint32(l2)))
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aO == 7 {
		goto o
	}
	l = B
p:
	if l == 0 {
		n = B
		goto q
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(e+l)+6)))
	n = at
q:
	if n == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(e+n<<2&28)+uint32(_consts[55])))
	if int32(uint32(v)>>16) != n {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+l)+12))
	C = e + au
	D = v & 65535
	E = D << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	F = C + E + v&65528 + 8
	w = aP
r:
	h = *(*float64)(unsafe.Add(a, uint32(F)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	o = e + aw
	bv = *(*float64)(unsafe.Add(a, uint32(o)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bv
	H = int64(*(*uint8)(unsafe.Add(a, uint32(o)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = H
	I = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = I
	bw = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	aT = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	aW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aW
	Fn9876(m, b+656, b+400, b+384, b+368, b+352)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+664))
	i = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	p = e + ay
	bx = *(*float64)(unsafe.Add(a, uint32(p)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bx
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = t
	by = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	K = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[57]))))
	L = int64(*(*uint8)(unsafe.Add(a, uint32(p)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = by
	aX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	Fn9876(m, b+688, b+336, b+320, b+304, b+288)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	N = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = N
	O = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = P
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	Fn9121(m, b+656, b+272, b+256, b+240)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+664))
	j = *(*float64)(unsafe.Add(a, uint32(b)+656))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	q = e + aB
	bz = *(*float64)(unsafe.Add(a, uint32(q)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bz
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	bA = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[58])))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[59]))))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(q)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bA
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	Fn9876(m, b+640, b+224, b+208, b+192, b+176)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	U = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = U
	V = 6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = V
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = W
	X = 7
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	Fn9121(m, b+512, b+160, b+144, b+128)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ba
	Y = *(*int64)(unsafe.Add(a, uint32(b)+520))
	k = *(*float64)(unsafe.Add(a, uint32(b)+512))
	g = b + 464
	r = b + 112
	aE = m.G0
	d = aE - 48
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if G == 6 {
		goto s
	}
	if G != 33 {
		goto t
	}
	bb = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bc
	Fn8721(m, d+32, d+16)
	a = m.M
	bd = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = be
	Fn8779(m, g, d)
	a = m.M
h:
	m.G0 = d + 48
	Z = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(Z+-1) {
		goto u
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto i
	}
j:
	Fn10017(m, 42, 243456)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
o:
	l = base.I32_trunc_sat_f64_u(bu)
	goto p
g:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aR
	Fn9162(m, b+656, b+416, 316048, 6064728)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+664))
	F = b + 656
	w = aS
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*float64)(unsafe.Add(a, uint32(r)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+base.I32_trunc_sat_f64_u(bB))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[16]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(aH)>>4) & 1)
	goto h
t:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto h
i:
	Fn9120(m, b+624, 2)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	Fn10157(m, b+608, b+80, 376, 6064800)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	Fn9306(m, b+512, b+64, b+48)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aa = w + -1
	if 3 < uint64(aa) {
		goto b
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto v
	}
	ab = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ab) {
		goto w
	}
	ac = ab
x:
	x = ac
k:
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	ad = J + -1
	if 3 < uint64(ad) {
		goto c
	}
	switch base.I32_wrap_i64(ad) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto y
	}
	ae = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ae) {
		goto z
	}
	af = ae
A:
	y = af
l:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	ag = R + -1
	if 3 < uint64(ag) {
		goto d
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto B
	}
	ah = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ah) {
		goto C
	}
	ai = ah
D:
	z = ai
m:
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = z
	aj = Y + -1
	if 3 < uint64(aj) {
		goto e
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto E
	}
	ak = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(ak) {
		goto F
	}
	al = ak
G:
	A = al
n:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = A
	am = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	br = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn9895(m, l0, b+32, b+16, b, 4, b+432)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.G0 = b + 2832
	return
u:
	if Z == 0 {
		goto j
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	aI = Fn10003(m, b+96)
	a = m.M
	if aI == 0 {
		goto j
	}
	goto i
b:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto k
v:
	if base.F64_ge(h, float64(0)) == 0 {
		goto H
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
H:
	bn = Fn9997(m, h)
	a = m.M
	x = bn
	goto k
w:
	ac = 9221120237041090560
	goto x
c:
	y = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
y:
	if base.F64_ge(i, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto c
	}
I:
	bo = Fn9997(m, i)
	a = m.M
	y = bo
	goto l
z:
	af = 9221120237041090560
	goto A
d:
	z = R<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto m
B:
	if base.F64_ge(j, float64(0)) == 0 {
		goto J
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
J:
	bp = Fn9997(m, j)
	a = m.M
	z = bp
	goto m
C:
	ai = 9221120237041090560
	goto D
e:
	A = Y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto n
E:
	if base.F64_ge(k, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
K:
	bq = Fn9997(m, k)
	a = m.M
	A = bq
	goto n
F:
	al = 9221120237041090560
	goto G
}
func Fn8718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, at, b, K, h, q, L, au, av, aw, ax, ay, N, O, r, d int32
	var o, C, u, v, i, P, az, aA, Q, R, S, aB, aC, T, D, E int32
	var s, U, aD, aE, V, aF, W, aG, X, Y, e, c, Z, p, w, aH int32
	var aI, aa, aJ, aK, aL, F, aM, aN, aO, ab, aP, x, aQ, aR, ac, aS int32
	var aT, aU, aV, aW, G, ad, aX, aY, ae, af, H, ag, ah, aZ, I, a0 int32
	var a1, a2 int32
	var t, f, g, ai, aj, a3, a4, a5 float64
	var j, J, ak, y, a6, a7, a8, a9, k, ba, bb, l, al, bc, bd, z int64
	var be, bf, bg, bh, am, bi, bj, n, an, ao, ap, A, bk, bl, bm, bn int64
	var aq, bo, bp, ar, as, bq, br, bs, bt, bu, bv, bw int64
	_, _, _, _ = aC, aD, aK, aT
	B = 0
	at = m.G0
	b = at - 480
	m.G0 = b
	K = -1
	t = float64(0)
	h = B
	q = B
	L = B
m:
	if K == 1 {
		g = t
		e = h
		c = q
		Z = L
		goto i
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if au != 0 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = q
	Fn10017(m, 42, 54416)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = b + 480
	return
a:
	goto p
b:
	aY = int32(m.ExcTag)
	bw = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aY == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return
i:
	if Z != 0 {
		goto s
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	p = c + e
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if w == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aH == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+aI)))
	if k == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(k) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	x = w
d:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	if uint32(x) < 2 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(aQ) <= 1 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+aR)+8))
	if n == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(n) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
f:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = c
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	bm = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	Fn9876(m, b+280, b+128, b+112, b+96, b+80)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = aU + -1
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 32
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aq+-1) {
		goto w
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto j
	}
	goto a
n:
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw == 6 {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = q
	Fn10017(m, 42, 54456)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto o
x:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = q
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	N = 32
	O = Fn10049(m, ay, N)
	a = m.M
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	o = d + O
	J = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = J
	ak = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(o))) = ak
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = J
	*(*uint8)(unsafe.Add(a, uint32(o)+34)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(o)+32)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = h
	f = base.F64_convert_i32_u(O)
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	C = 2
	u = Fn10114(m, r, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	v = d + u
	*(*uint8)(unsafe.Add(a, uint32(v)+32)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = f
	Fn10056(m, u)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	i = Fn10106(m, r, C)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	P = *(*int32)(unsafe.Add(a, _consts[60]))
	az = Fn10113(m, P+6, u)
	a = m.M
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+392)) = base.F64_convert_i32_u(az)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	Fn10112(m, i, r, b+208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	aA = Fn10113(m, P+7, u)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+392)) = base.F64_convert_i32_u(aA)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	Q = 1
	Fn10112(m, i, Q, b+192)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[13]))
	S = R + Q
	*(*int32)(unsafe.Add(a, _consts[13])) = S
	aB = *(*int32)(unsafe.Add(a, _consts[14]))
	if R < aB {
		W = S
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d
	aC = 0
	T = *(*int32)(unsafe.Add(a, _consts[13]))
	D = *(*int32)(unsafe.Add(a, _consts[14]))
	if T <= D {
		U = D
		goto y
	}
	E = D
z:
	if E != 0 {
		goto A
	}
	s = 8
B:
	if s < T {
		E = s
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = s
	U = s
y:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[15]))
	V = Fn8674(m, aE, U*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[15])) = V
	if V != 0 {
		goto C
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aG = *(*int32)(unsafe.Add(a, _consts[15]))
	X = aG + W*164 + -164
	Y = b + 228
	if Y == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	g = f
	e = i
	c = d
	Z = 0
	goto i
C:
	aF = *(*int32)(unsafe.Add(a, _consts[13]))
	W = aF
	goto k
A:
	s = E << 1
	goto B
D:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	x = w
	goto d
s:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = aL + -1
	ba = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ba
	bb = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bb
	F = c + e
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(aM) < 2 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(aN) <= 1 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+aO)+8))
	if l == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(l) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
h:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = c
	be = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	bg = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bh
	Fn9870(m, b+232, b+176, b+160, b+144)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto v
t:
	if k&4398046511104 != 0 {
		*(*float64)(unsafe.Add(a, uint32(b)+464)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+460)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+476)) = c
		aa = b + 328
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		aJ = *(*int32)(unsafe.Add(a, uint32(p)))
		x = aJ
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+328)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	x = w
	goto d
g:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	goto h
E:
	if l&4398046511104 != 0 {
		*(*float64)(unsafe.Add(a, uint32(b)+464)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+460)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+476)) = c
		ab = b + 264
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+264)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto h
e:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	goto f
u:
	if n&4398046511104 != 0 {
		*(*float64)(unsafe.Add(a, uint32(b)+464)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+460)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+476)) = c
		ac = b + 312
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto f
j:
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(a3) == 87832 {
		goto a
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	as = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = c
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	Fn9303(m, b+440, b+48, b+32, 132808088)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if G&-129 == 67 {
		goto a
	}
	if G < 6 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+440))
	ad = 0
	if base.B2i32(G != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a4) != ad) == ad {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = c
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	Fn9306(m, b+408, b+16, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	goto a
w:
	if aq == 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = c
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	aV = Fn10003(m, b+64)
	a = m.M
	if aV == 0 {
		goto a
	}
	goto j
q:
	ae = int32(bw)
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	H = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = b + 228
	ah = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if ah == 0 {
		goto l
	}
	if ag == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if aZ == ag {
		goto F
	}
	I = 0
G:
	if I != 0 {
		a0 = *(*int32)(unsafe.Add(a, uint32(b)+476))
		a5 = *(*float64)(unsafe.Add(a, uint32(b)+464))
		a1 = *(*int32)(unsafe.Add(a, uint32(b)+460))
		K = I
		t = a5
		h = a1
		q = a0
		L = af
		goto m
	}
	Fn66(m, H, af)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	I = ah
	goto G
}
func Fn8805(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, h, e, i, x, y, z, f, A, B, C, j, D int32
	var E, k, g, F, G, H, I, l, J, K, L, N, O int32
	var P, Q, n, c, o, p, q, R, S, T, U, r, V, W, X, Y int64
	var Z, d, s, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, t float64
	u = m.G0
	b = u - 240
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v != 11 {
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	Fn8795(m, b+192, b+128)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 72
	ai = *(*float64)(unsafe.Add(a, uint32(b)+192))
	h = base.I32_trunc_sat_f64_u(ai)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(h)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = e + base.I32_trunc_sat_f64_u(aj)
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(e+x)))
	z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_sub(base.F64_convert_i32_u(y), base.F64_convert_i32_s(z))
	f = e + h
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(A) < 2 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 < uint32(B) {
		goto h
	}
g:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
b:
	p = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	D = Fn10148(m, b+112, b+96)
	a = m.M
	if D == -1 {
		goto e
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	Fn8932(m, b+160, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	ak = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ak))
	k = Fn10106(m, 0, 1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(k)
	g = e + k
	V = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
i:
	W = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	Fn8933(m, b+144, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.F64_ne(al, float64(0)) != 0 {
		goto j
	}
	t = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 240
	return
f:
	Fn10017(m, 42, 61912)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = *(*int64)(unsafe.Add(a, uint32(e+C)+8))
	if c == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		j = b + 176
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
l:
	Fn10017(m, 42, 49832)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = float64(0)
	goto k
m:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn8930(m, b+144, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto e
j:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if H == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(e+I)))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
d:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	if V != 11 {
		goto l
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	J = Fn8755(m, b+32, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != -1 {
		goto i
	}
	goto m
c:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	goto d
n:
	if d&4398046511104 != 0 {
		l = b + 144
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto d
}
func Fn9267(m *base.Module) int32 {
	a := m.M
	var f2, f3, b, v, f4, f5, aL, f6, f7, f8, f9, ga, gb, gc, bE, c int32
	var bF, l, g, gd, f, bG, ge, gf, X, bH, gg, Y, gh, gi, bI, bJ int32
	var aM, bK, bL, bM, aN, aO, bN, gj, gk, gl, gm, gn, bO, bP, Z, gp int32
	var gq, bQ, bR, gr, gs, gt, bS, gu, gv, bT, gw, e, w, gx, gy, gz int32
	var gA, gB, gC, gD, gE, bU, aP, bV, aa, n, ab, gF, gG, gH, gI, gJ int32
	var gK, gL, bW, aQ, x, gM, gN, gO, gP, gQ, y, z, bX, bY, aR, gR int32
	var bZ, A, b0, b1, gS, gT, gU, b2, b3, b4, B, gV, b5, gW, b6, gX int32
	var gY, gZ, g0, g1, g2, g3, b7, o, b8, C, aS, D, g4, g5, g6, g7 int32
	var g8, g9, ha, b9, aT, aU, ca, cb, i, hb, aV, hc, hd, he, ac, ad int32
	var hf, cc, cd, ce, cf, hg, hh, aW, hi, cg, ch, hj, hk, hl, ci, cj int32
	var ck, hm, cl, cm, hn, ho, aX, hp, hq, hr, ae, af, hs, cn, co, cp int32
	var cq, ht, hu, aY, hv, cr, cs, hw, hx, hy, ct, cu, cv, hz, cw, cx int32
	var hA, hB, p, cy, hC, hD, hE, hF, hG, hH, hI, cz, aZ, cA, E, q int32
	var cB, hJ, hK, hL, hM, hN, hO, hP, cC, a0, a1, hQ, a2, cD, j, hR int32
	var a3, hS, hT, hU, ag, ah, hV, cE, cF, cG, cH, hW, hX, a4, hY, cI int32
	var cJ, hZ, h0, h1, cK, cL, cM, h2, cN, cO, F, h3, a5, h4, h5, h6 int32
	var ai, aj, h7, cP, cQ, cR, cS, h8, h9, a6, ia, cT, cU, ib, ic, id int32
	var cV, cW, cX, ie, cY, cZ, ig, ih, ii, ij, c0, ik, c1, il, G, r int32
	var c2, c3, a7, im, c4, H, c5, c6, in, io, ip, c7, c8, c9, I, iq int32
	var da, a8, ir, is, db, dc, J, it, a9, iu, iv, iw, ak, al, ix, dd int32
	var de, df, dg, iy, iz, ba, iA, dh, di, iB, iC, iD, dj, dk, dl, iE int32
	var dm, dn, iF, am, K, L, iG, bb, iH, iI, iJ, an, ao, iK, do, dp int32
	var dq, dr, iL, iM, bc, iN, ds, dt, iO, iP, iQ, du, dv, dw, iR, dx int32
	var dy, N, iS, bd, iT, iU, iV, ap, aq, iW, dz, dA, dB, dC, iX, iY int32
	var be, iZ, dD, dE, i0, i1, i2, dF, dG, dH, i3, dI, dJ, O, i4, bf int32
	var i5, i6, i7, ar, as, i8, dK, dL, dM, dN, i9, ja, bg, jb, dO, dP int32
	var jc, jd, je, dQ, dR, dS, jf, dT, dU, P, jg, bh, jh, ji, jj, at int32
	var au, jk, dV, dW, dX, dY, jl, jm, bi, jn, dZ, d0, jo, jp, jq, d1 int32
	var d2, d3, jr, d4, d5, Q, js, bj, jt, ju, jv, av, aw, jw, d6, d7 int32
	var d8, d9, jx, jy, bk, jz, ea, eb, jA, jB, jC, ec, ed, ee, jD, ef int32
	var eg, s, jE, bl, jF, jG, jH, ax, ay, jI, eh, ei, ej, ek, jJ, jK int32
	var bm, jL, el, em, jM, jN, jO, en, eo, ep, jP, eq, er, R, jQ, bn int32
	var jR, jS, jT, az, aA, jU, es, et, eu, ev, jV, jW, bo, jX, ew, ex int32
	var jY, jZ, j0, ey, ez, eA, j1, eB, eC, t, j2, bp, j3, j4, j5, aB int32
	var aC, j6, eD, eE, eF, eG, j7, j8, bq, j9, eH, eI, ka, kb, kc, eJ int32
	var eK, eL, kd, eM, eN, S, ke, br, kf, kg, kh, aD, aE, ki, eO, eP int32
	var eQ, eR, kj, kk, bs, kl, eS, eT, km, kn, ko, eU, eV, eW, kp, eX int32
	var eY, kq, kr, ks, kt, ku, kv, kw, kx, eZ, bt, ky, e0, T, kz, bu int32
	var kA, kB, kC, aF, aG, kD, e1, e2, e3, e4, kE, kF, bv, kG, e5, e6 int32
	var kH, kI, kJ, e7, e8, e9, kK, fa, fb, kL, U, kM, bw, kN, kO, kP int32
	var aH, aI, kQ, fc, fd, fe, ff, kR, kS, bx, kT, fg, fh, kU, kV, kW int32
	var fi, fj, fk, kX, fl, fm, fn, fo, fp, kY, u, kZ, fq, k0, k1, k2 int32
	var k3, k4, k5, k, k6, k7, by, k8, k9, la, lb, lc, ld, bz, h, le int32
	var lf, lg, lh, bA, li, lj, lk, aJ, aK, ll, fr, fs, ft, fu, lm, ln int32
	var bB, lo, fv, fw, lp, lq, lr, fx, fy, fz, ls, fA, fB, d, lt, lu int32
	var lv, lw, lx, ly, lz int32
	var fC, fD, fE, fF, fG, lA, lB, fH, lC, lD, lE, lF, fI, lG, fJ, fK int64
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW int64
	var lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, V float64
	var bC, fX, fY, lW, lX, lY, lZ, l0, l1, l2, l3, l4, l5, l6, l7, l8 float64
	var l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo float64
	var mp, mq, W, bD, fZ, f0, mr, ms, mt, mu, mv, mw, mx, my, mz, mA float64
	var mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ float64
	var mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6 float64
	var m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, f1, nj, nk, nl float64
	var nm, nn, no, np, nq, nr, ns, nt float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = f2, f5, f7, ga, gd, gp, gq, gw, gx, gz, gC, gG, gJ, gS, gT, gV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gY, g1, g5, g8, he, hn, hr, hA, hD, hG, hK, hN, hU, h6, ig, ij
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = in, io, iq, iw, iF, iJ, iV, i7, jj, jv, jH, jT, j5, kh, ks, kv
	_, _, _, _, _, _, _, _, _, _, _ = ky, kC, kL, kP, kZ, k0, k3, k8, lb, le, lk
	f2 = 0
	fC = 0
	f3 = m.G0
	b = f3 - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fC
	v = *(*int32)(unsafe.Add(a, _consts[63]))
	f4 = *(*int32)(unsafe.Add(a, _consts[64]))
	if f4 <= v {
		goto k
	}
	f5 = 0
	aL = *(*int32)(unsafe.Add(a, _consts[65]))
	f6 = *(*int32)(unsafe.Add(a, _consts[64]))
	if f6 <= v {
		bE = -1
		goto l
	}
	lH = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(lH, float64(0)) != 0 {
		goto W
	}
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[0]))
	lI = *(*float64)(unsafe.Add(a, _consts[67]))
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(f8+base.I32_trunc_sat_f64_u(lI)+v<<1)+4)))
	c = f9
X:
	if c == -1 {
		goto k
	}
	bF = 1
	l = int32(uint32(aL)>>4) & bF
	g = int32(uint32(aL)>>7) & bF
	*(*int64)(unsafe.Add(a, _consts[68])) = 1
	gd = 0
	*(*int64)(unsafe.Add(a, _consts[69])) = 0
	f = *(*int32)(unsafe.Add(a, _consts[70]))
	if 99 < c {
		goto Y
	}
	switch c + -83 {
	case 0, 4:
		goto c
	case 1, 2, 3:
		goto d
	default:
	}
	if c != 68 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, _consts[63])) = v + 1
	bG = Fn9251(m, c)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto b
	}
	if bG < 0 {
		goto m
	}
	fD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fD
	fE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fD
	gf = 0
	X = Fn9248(m, f, bG)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, _consts[65]))
	if bH&2 == gf {
		Y = X
		goto n
	}
	if X < 1 {
		Y = X
		goto n
	}
	gg = Fn9247(m, f, X, base.B2i32(bH&144 == 0))
	a = m.M
	Y = gg
n:
	lK = *(*float64)(unsafe.Add(a, uint32(b+176)))
	if base.F64_ne(lK, float64(0)) != 0 {
		goto Z
	}
	gh = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = Y
	aO = gh
aa:
	if aN != 1 {
		goto f
	}
	lM = *(*float64)(unsafe.Add(a, _consts[71]))
	bN = aO + base.I32_trunc_sat_f64_u(lM) + f<<3
	gj = *(*int32)(unsafe.Add(a, uint32(bN)))
	if gj != 0 {
		goto f
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if gk < 1114111 {
		goto f
	}
	gl = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = f
	gm = Fn8843(m, 3, gl)
	a = m.M
	Z = gm
ab:
	fF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fF
	fG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fG
	gp = 0
	lA = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lA
	gq = 8
	lB = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lB
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fF
	lO = *(*float64)(unsafe.Add(a, _consts[69]))
	fH = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	bQ = Fn10151(m, b+160, b+144)
	a = m.M
	if bQ != 2 {
		bS = bQ
		goto ac
	}
	if fH == 2 {
		goto o
	}
	if fH&4294967167 != 67 {
		goto o
	}
	bR = base.I32_trunc_sat_f64_u(lO)
	if bR == 0 {
		d = Z
		goto a
	}
	gr = 0
	gs = *(*int32)(unsafe.Add(a, _consts[0]))
	gt = *(*int32)(unsafe.Add(a, uint32(gs+bR)))
	bS = base.B2i32(gt == gr)
ac:
	if bS != 0 {
		d = Z
		goto a
	}
o:
	gu = Fn8852(m, Z)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto b
	}
	d = gu
a:
	m.G0 = b + 368
	return d
ad:
	fV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fV
	fW = 4676340600675500032
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fV
	Fn9243(m, b, b+32)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	fT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fT
	fU = 4676335103117361152
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fT
	Fn9243(m, b, b+80)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	fR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fR
	fS = 4676329605559222272
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fR
	Fn9243(m, b, b+64)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	fP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fP
	fQ = 4676324108001083392
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fP
	Fn9243(m, b, b+48)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	fN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fN
	fO = 4676297719722016768
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fN
	Fn9243(m, b, b+96)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fL
	fM = 4676292222163877888
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fL
	Fn9243(m, b, b+16)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fJ
	fK = 4673003582885199872
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fK
	*(*int64)(unsafe.Add(a, uint32(b))) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fJ
	Fn9243(m, b, b)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c = bE
	goto X
W:
	ga = 0
	gb = *(*int32)(unsafe.Add(a, _consts[0]))
	lJ = *(*float64)(unsafe.Add(a, _consts[67]))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(gb+base.I32_trunc_sat_f64_u(lJ)+v)+4)))
	bE = gc
	goto l
m:
	if c == 107 {
		goto aj
	}
	if c != 48 {
		goto ak
	}
	hA = 0
	hB = *(*int32)(unsafe.Add(a, _consts[63]))
	p = hB + 1
	*(*int32)(unsafe.Add(a, _consts[63])) = p
	cy = *(*int32)(unsafe.Add(a, _consts[64]))
	if cy <= p {
		goto g
	}
	hC = *(*int32)(unsafe.Add(a, _consts[64]))
	if hC <= p {
		cz = -1
		goto p
	}
	mb = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(mb, float64(0)) != 0 {
		goto al
	}
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[0]))
	mc = *(*float64)(unsafe.Add(a, _consts[67]))
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(hE+base.I32_trunc_sat_f64_u(mc)+p<<1)+4)))
	aZ = hF
am:
	if 9 < uint32(aZ+-48) {
		goto g
	}
	if l|g != 0 {
		goto ah
	}
	if 55 < uint32(aZ) {
		goto g
	}
	cA = 0
	E = cA
	q = p
	cB = cA
an:
	if cy <= q {
		j = E
		goto h
	}
	hJ = *(*int32)(unsafe.Add(a, _consts[64]))
	if hJ <= q {
		cC = -1
		goto q
	}
	me = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(me, float64(0)) != 0 {
		goto ao
	}
	hK = 0
	hL = *(*int32)(unsafe.Add(a, _consts[0]))
	mf = *(*float64)(unsafe.Add(a, _consts[67]))
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(hL+base.I32_trunc_sat_f64_u(mf)+q<<1)+4)))
	a0 = hM
ap:
	if uint32(a0+-56) < 4294967288 {
		j = E
		goto h
	}
	a1 = a0 + E<<3 + -48
	if 255 < a1 {
		j = E
		goto h
	}
	hQ = 0
	a2 = 1
	cD = q + a2
	*(*int32)(unsafe.Add(a, _consts[63])) = cD
	if cB&a2 == hQ {
		E = a1
		q = cD
		cB = a2
		goto an
	}
	j = a1
h:
	hR = m.G0
	a3 = hR - 16
	m.G0 = a3
	hS = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if hS&2 != 0 {
		goto aq
	}
	hT = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = hT
ar:
	h2 = 0
	cN = Fn8843(m, 1, h2)
	a = m.M
	mk = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(cM+cN*24+base.I32_trunc_sat_f64_u(mk))+4)) = j
	cO = cN
as:
	m.G0 = a3 + 16
	d = cO
	goto a
r:
	if 8 < uint32(c+-49) {
		goto m
	}
	bT = -1
	gw = 0
	e = *(*int32)(unsafe.Add(a, _consts[63]))
	w = *(*int32)(unsafe.Add(a, _consts[64]))
	gx = base.B2i32(w <= e)
	if w <= e {
		x = bT
		goto i
	}
	gy = *(*int32)(unsafe.Add(a, _consts[64]))
	if gy <= e {
		bU = -1
		goto s
	}
	lP = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(lP, float64(0)) != 0 {
		goto at
	}
	gz = 0
	gA = *(*int32)(unsafe.Add(a, _consts[0]))
	lQ = *(*float64)(unsafe.Add(a, _consts[67]))
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(gA+base.I32_trunc_sat_f64_u(lQ)+e<<1)+4)))
	aP = gB
au:
	if uint32(aP+-58) < 4294967286 {
		x = bT
		goto i
	}
	bV = aP
	aa = 0
	n = e + 1
av:
	*(*int32)(unsafe.Add(a, _consts[63])) = n
	if aa < 214748364 {
		goto aw
	}
	ab = aa
ax:
	if w == n {
		x = ab
		goto i
	}
	gF = *(*int32)(unsafe.Add(a, _consts[64]))
	if gF <= n {
		bW = -1
		goto t
	}
	lS = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(lS, float64(0)) != 0 {
		goto ay
	}
	gG = 0
	gH = *(*int32)(unsafe.Add(a, _consts[0]))
	lT = *(*float64)(unsafe.Add(a, _consts[67]))
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(gH+base.I32_trunc_sat_f64_u(lT)+n<<1)+4)))
	aQ = gI
az:
	if 4294967286 <= uint32(aQ+-58) {
		bV = aQ
		aa = ab
		n = n + 1
		goto av
	}
	x = ab
i:
	gM = *(*int32)(unsafe.Add(a, _consts[73]))
	if gM < x {
		goto aA
	}
	gN = 0
	gO = *(*int32)(unsafe.Add(a, _consts[0]))
	gP = 5
	gQ = m.G0
	y = gQ - 16
	m.G0 = y
	z = *(*int32)(unsafe.Add(a, _consts[74]))
	bX = z + 1
	bY = bX * 24
	aR = *(*int32)(unsafe.Add(a, _consts[75]))
	if aR < bY {
		goto aB
	}
	lV = *(*float64)(unsafe.Add(a, _consts[72]))
	fY = lV
aC:
	gT = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = bX
	gU = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = z*24 + base.I32_trunc_sat_f64_u(fY)
	b3 = 2147483647
	if uint32(b2) < uint32(b3) {
		goto aD
	}
	b4 = b3
aE:
	B = gU + b4
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(gN)
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(gP)
	m.G0 = y + 16
	gV = 0
	lW = *(*float64)(unsafe.Add(a, _consts[72]))
	b5 = gO + z*24 + base.I32_trunc_sat_f64_u(lW)
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = x
	gW = *(*int32)(unsafe.Add(a, _consts[65]))
	b6 = 1
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = int32(uint32(gW)>>(uint(b6)%32)) & b6
	d = z
	goto a
d:
	if c&-33 != 80 {
		goto r
	}
	if aL&144 == 0 {
		goto r
	}
	goto c
Y:
	switch c + -115 {
	case 0, 4:
		goto c
	case 1, 2, 3:
		goto d
	default:
	}
	if c == 100 {
		goto c
	}
	goto d
b:
	return 0
Z:
	gi = 0
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = Fn9248(m, f, Y)
	a = m.M
	aM = Fn9250(m, f, bJ, 1114111)
	a = m.M
	bK = aM << 3
	if bK == gi {
		goto aF
	}
	lL = *(*float64)(unsafe.Add(a, _consts[71]))
	bL = bI + base.I32_trunc_sat_f64_u(lL)
	bM = 3
	base.MemoryCopy(m, bL+f<<(uint(bM)%32), bL+(bJ+f)<<(uint(bM)%32), bK)
aF:
	*(*int32)(unsafe.Add(a, _consts[70])) = aM + f
	aN = aM
	aO = bI
	goto aa
f:
	gn = 0
	bO = Fn8843(m, 2, gn)
	a = m.M
	lN = *(*float64)(unsafe.Add(a, _consts[72]))
	bP = aO + bO*24 + base.I32_trunc_sat_f64_u(lN)
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = f
	Z = bO
	goto ab
s:
	aP = bU
	goto au
at:
	gC = 0
	gD = *(*int32)(unsafe.Add(a, _consts[0]))
	lR = *(*float64)(unsafe.Add(a, _consts[67]))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(gD+base.I32_trunc_sat_f64_u(lR)+e)+4)))
	bU = gE
	goto s
aw:
	ab = aa*10 + bV + -48
	goto ax
t:
	aQ = bW
	goto az
ay:
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[0]))
	lU = *(*float64)(unsafe.Add(a, _consts[67]))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(gK+base.I32_trunc_sat_f64_u(lU)+n)+4)))
	bW = gL
	goto t
aA:
	if l|g != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = e
	if w <= e {
		goto aG
	}
	gX = *(*int32)(unsafe.Add(a, _consts[64]))
	if gX <= e {
		b7 = -1
		goto u
	}
	lX = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(lX, float64(0)) != 0 {
		goto aH
	}
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[0]))
	lY = *(*float64)(unsafe.Add(a, _consts[67]))
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(gZ+base.I32_trunc_sat_f64_u(lY)+e<<1)+4)))
	o = g0
aI:
	if 55 < o {
		goto aJ
	}
aG:
	b8 = 0
	C = b8
	aS = b8
aK:
	D = e + aS
	if w <= D {
		i = C
		goto j
	}
	g4 = *(*int32)(unsafe.Add(a, _consts[64]))
	if g4 <= D {
		b9 = -1
		goto v
	}
	l0 = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(l0, float64(0)) != 0 {
		goto aL
	}
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, _consts[0]))
	l1 = *(*float64)(unsafe.Add(a, _consts[67]))
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(g6+base.I32_trunc_sat_f64_u(l1)+D<<1)+4)))
	aT = g7
aM:
	if uint32(aT+-56) < 4294967288 {
		i = C
		goto j
	}
	aU = aT + C<<3 + -48
	if 255 < aU {
		i = C
		goto j
	}
	ca = 1
	*(*int32)(unsafe.Add(a, _consts[63])) = D + ca
	cb = aS + ca
	if cb != 3 {
		C = aU
		aS = cb
		goto aK
	}
	i = aU
j:
	hb = m.G0
	aV = hb - 16
	m.G0 = aV
	hc = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if hc&2 != 0 {
		goto aN
	}
	hd = *(*int32)(unsafe.Add(a, _consts[0]))
	ck = hd
aO:
	hm = 0
	cl = Fn8843(m, 1, hm)
	a = m.M
	l6 = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(ck+cl*24+base.I32_trunc_sat_f64_u(l6))+4)) = i
	cm = cl
aP:
	m.G0 = aV + 16
	d = cm
	goto a
aB:
	if aR != 0 {
		goto aQ
	}
	V = float64(8192)
aR:
	if base.F64_gt(V, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(V, float64(2.147483648e+09)) == 0 {
		goto w
	}
	bZ = base.I32_trunc_sat_f64_s(V)
aS:
	A = bZ
aT:
	if A < bY {
		A = A << 1
		goto aT
	}
	Fn8829(m, y, A)
	a = m.M
	lC = *(*int64)(unsafe.Add(a, uint32(y)+8))
	bC = *(*float64)(unsafe.Add(a, uint32(y)))
	fX = *(*float64)(unsafe.Add(a, _consts[72]))
	if base.F64_eq(fX, float64(0)) != 0 {
		goto x
	}
	b0 = z * 24
	if b0 == 0 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, b1+base.I32_trunc_sat_f64_u(bC), b1+base.I32_trunc_sat_f64_u(fX), b0)
x:
	*(*int64)(unsafe.Add(a, _consts[76])) = lC
	gS = 0
	*(*float64)(unsafe.Add(a, _consts[72])) = bC
	*(*int32)(unsafe.Add(a, _consts[75])) = A
	fY = bC
	goto aC
w:
	gR = Fn10005(m, V)
	a = m.M
	bZ = gR
	goto aS
aQ:
	V = base.F64_convert_i32_s(aR)
	goto aR
aD:
	b4 = b2
	goto aE
aJ:
	hn = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = e + 1
	ho = m.G0
	aX = ho - 16
	m.G0 = aX
	hp = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if hp&2 != 0 {
		goto aU
	}
	hq = *(*int32)(unsafe.Add(a, _consts[0]))
	cv = hq
aV:
	hz = 0
	cw = Fn8843(m, 1, hz)
	a = m.M
	ma = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(cv+cw*24+base.I32_trunc_sat_f64_u(ma))+4)) = o
	cx = cw
aW:
	m.G0 = aX + 16
	d = cx
	goto a
u:
	o = b7
	goto aI
aH:
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[0]))
	lZ = *(*float64)(unsafe.Add(a, _consts[67]))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g2+base.I32_trunc_sat_f64_u(lZ)+e)+4)))
	b7 = g3
	goto u
v:
	aT = b9
	goto aM
aL:
	g8 = 0
	g9 = *(*int32)(unsafe.Add(a, _consts[0]))
	l2 = *(*float64)(unsafe.Add(a, _consts[67]))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g9+base.I32_trunc_sat_f64_u(l2)+D)+4)))
	b9 = ha
	goto v
aN:
	he = 0
	ac = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn8835(m, aV, 1)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	hf = *(*int32)(unsafe.Add(a, _consts[70]))
	l3 = *(*float64)(unsafe.Add(a, _consts[71]))
	cc = hf<<3 + base.I32_trunc_sat_f64_u(l3)
	cd = 2147483647
	if uint32(cc) < uint32(cd) {
		goto aX
	}
	ce = cd
aY:
	cf = ad + ce
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(cf))) = i
	hg = 0
	hh = *(*int32)(unsafe.Add(a, _consts[70]))
	aW = 1
	*(*int32)(unsafe.Add(a, _consts[70])) = hh + aW
	hi = *(*int32)(unsafe.Add(a, _consts[65]))
	cg = Fn9247(m, ac, aW, base.B2i32(hi&144 == hg))
	a = m.M
	if aW < cg {
		goto y
	}
	l4 = *(*float64)(unsafe.Add(a, _consts[71]))
	ch = ad + base.I32_trunc_sat_f64_u(l4) + ac<<3
	hj = *(*int32)(unsafe.Add(a, uint32(ch)))
	if hj != i {
		goto y
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if hk == i {
		goto aZ
	}
y:
	hl = 0
	ci = Fn8843(m, 2, hl)
	a = m.M
	l5 = *(*float64)(unsafe.Add(a, _consts[72]))
	cj = ad + ci*24 + base.I32_trunc_sat_f64_u(l5)
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = ac
	cm = ci
	goto aP
aX:
	ce = cc
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, _consts[70])) = ac
	ck = ad
	goto aO
aU:
	hr = 0
	ae = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn8835(m, aX, 1)
	a = m.M
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	hs = *(*int32)(unsafe.Add(a, _consts[70]))
	l7 = *(*float64)(unsafe.Add(a, _consts[71]))
	cn = hs<<3 + base.I32_trunc_sat_f64_u(l7)
	co = 2147483647
	if uint32(cn) < uint32(co) {
		goto a0
	}
	cp = co
a1:
	cq = af + cp
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(cq))) = o
	ht = 0
	hu = *(*int32)(unsafe.Add(a, _consts[70]))
	aY = 1
	*(*int32)(unsafe.Add(a, _consts[70])) = hu + aY
	hv = *(*int32)(unsafe.Add(a, _consts[65]))
	cr = Fn9247(m, ae, aY, base.B2i32(hv&144 == ht))
	a = m.M
	if aY < cr {
		goto z
	}
	l8 = *(*float64)(unsafe.Add(a, _consts[71]))
	cs = af + base.I32_trunc_sat_f64_u(l8) + ae<<3
	hw = *(*int32)(unsafe.Add(a, uint32(cs)))
	if hw != o {
		goto z
	}
	hx = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if hx == o {
		goto a2
	}
z:
	hy = 0
	ct = Fn8843(m, 2, hy)
	a = m.M
	l9 = *(*float64)(unsafe.Add(a, _consts[72]))
	cu = af + ct*24 + base.I32_trunc_sat_f64_u(l9)
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = ae
	cx = ct
	goto aW
a0:
	cp = cn
	goto a1
a2:
	*(*int32)(unsafe.Add(a, _consts[70])) = ae
	cv = af
	goto aV
ak:
	iF = 0
	am = *(*int32)(unsafe.Add(a, _consts[63]))
	K = am + 1
	*(*int32)(unsafe.Add(a, _consts[63])) = K
	switch c + -110 {
	case 0:
		goto a3
	case 1, 2, 3, 5, 9:
		goto a4
	case 4:
		goto a5
	case 6:
		goto a6
	case 7:
		goto a7
	case 8:
		goto a8
	case 10:
		goto a9
	default:
	}
	switch c + -99 {
	case 0:
		goto ba
	default:
	case 3:
		goto bb
	}
a4:
	if l|g == 0 {
		u = am
		goto bc
	}
	if g != 0 {
		goto bd
	}
	f1 = base.F64_convert_i32_u(g)
be:
	fp = b + 352
	*(*int64)(unsafe.Add(a, uint32(fp)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(fp))) = base.F64_convert_i32_u((base.B2i32(uint32(c+-123) < 3) | (base.B2i32(c == 93) | (base.B2i32(c == 91) | (base.B2i32(c&-2 == 40) | (base.B2i32(c == 63) | (base.B2i32(c == 43) | (base.B2i32(c&-5 == 42) | (base.B2i32(c == 36) | base.B2i32(c&-3 == 92))))))))) & 1)
	if c == 47 {
		goto A
	}
	nj = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_ne(nj, float64(0)) != 0 {
		goto A
	}
	if base.F64_eq(f1, float64(0)) != 0 {
		goto ad
	}
A:
	kY = *(*int32)(unsafe.Add(a, _consts[63]))
	u = kY + -1
bc:
	kZ = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = u
	fq = *(*int32)(unsafe.Add(a, _consts[64]))
	if fq <= u {
		k = -1
		goto B
	}
	nk = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(nk, float64(0)) != 0 {
		goto bf
	}
	k0 = 0
	k1 = *(*int32)(unsafe.Add(a, _consts[0]))
	nl = *(*float64)(unsafe.Add(a, _consts[67]))
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(k1+base.I32_trunc_sat_f64_u(nl)+u<<1)+4)))
	k = k2
B:
	*(*int32)(unsafe.Add(a, _consts[77])) = 1
	if k&-1024 != 55296 {
		h = k
		goto e
	}
	k6 = 0
	k7 = *(*int32)(unsafe.Add(a, _consts[65]))
	if k7&144 == k6 {
		h = k
		goto e
	}
	by = u + 1
	if fq <= by {
		h = k
		goto e
	}
	nn = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(nn, float64(0)) != 0 {
		goto bg
	}
	k8 = 0
	k9 = *(*int32)(unsafe.Add(a, _consts[0]))
	no = *(*float64)(unsafe.Add(a, _consts[67]))
	la = int32(*(*uint16)(unsafe.Add(a, uint32(k9+base.I32_trunc_sat_f64_u(no)+by<<1)+4)))
	bz = la
bh:
	if bz&64512 != 56320 {
		h = k
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 2
	h = k<<10 + bz + -56613888
e:
	le = 0
	lf = *(*int32)(unsafe.Add(a, _consts[77]))
	lg = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = lf + lg
	lh = m.G0
	bA = lh - 16
	m.G0 = bA
	li = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if li&2 != 0 {
		goto bi
	}
	lj = *(*int32)(unsafe.Add(a, _consts[0]))
	fz = lj
bj:
	ls = 0
	fA = Fn8843(m, 1, ls)
	a = m.M
	nt = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(fz+fA*24+base.I32_trunc_sat_f64_u(nt))+4)) = h
	fB = fA
bk:
	m.G0 = bA + 16
	d = fB
	goto a
aj:
	ig = 0
	ih = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = ih + 1
	mp = *(*float64)(unsafe.Add(a, _consts[78]))
	if base.F64_ne(mp, float64(0)) != 0 {
		goto C
	}
	if l != 0 {
		goto C
	}
	if g == 0 {
		goto bl
	}
C:
	Fn9268(m, b+320)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto b
	}
	ij = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	ik = 5
	c1 = 1
	il = m.G0
	G = il - 16
	m.G0 = G
	r = *(*int32)(unsafe.Add(a, _consts[74]))
	c2 = r + c1
	c3 = c2 * 24
	a7 = *(*int32)(unsafe.Add(a, _consts[75]))
	if a7 < c3 {
		goto bm
	}
	mq = *(*float64)(unsafe.Add(a, _consts[72]))
	f0 = mq
bn:
	io = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = c2
	ip = *(*int32)(unsafe.Add(a, _consts[0]))
	c7 = r*24 + base.I32_trunc_sat_f64_u(f0)
	c8 = 2147483647
	if uint32(c7) < uint32(c8) {
		goto bo
	}
	c9 = c8
bp:
	I = ip + c9
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+1)) = uint8(c1)
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ik)
	m.G0 = G + 16
	iq = 0
	mr = *(*float64)(unsafe.Add(a, _consts[72]))
	da = c0 + r*24 + base.I32_trunc_sat_f64_u(mr)
	ms = *(*float64)(unsafe.Add(a, _consts[79]))
	a8 = base.I32_trunc_sat_f64_u(ms)
	ir = *(*int32)(unsafe.Add(a, uint32(c0+a8)))
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = ir
	is = *(*int32)(unsafe.Add(a, _consts[65]))
	db = 1
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = int32(uint32(is)>>(uint(db)%32)) & db
	lE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lF
	dc = b + 352
	Fn10120(m, dc, a8, b+128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_s(r)
	fI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fI
	lG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lG
	Fn10120(m, dc, a8, b+112)
	a = m.M
	d = r
	goto a
g:
	F = 0
	h3 = m.G0
	a5 = h3 - 16
	m.G0 = a5
	h4 = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if h4&2 != 0 {
		goto bq
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[0]))
	cX = h5
br:
	ie = 0
	cY = Fn8843(m, 1, ie)
	a = m.M
	mo = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(cX+cY*24+base.I32_trunc_sat_f64_u(mo))+4)) = F
	cZ = cY
bs:
	m.G0 = a5 + 16
	d = cZ
	goto a
p:
	aZ = cz
	goto am
al:
	hG = 0
	hH = *(*int32)(unsafe.Add(a, _consts[0]))
	md = *(*float64)(unsafe.Add(a, _consts[67]))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH+base.I32_trunc_sat_f64_u(md)+p)+4)))
	cz = hI
	goto p
q:
	a0 = cC
	goto ap
ao:
	hN = 0
	hO = *(*int32)(unsafe.Add(a, _consts[0]))
	mg = *(*float64)(unsafe.Add(a, _consts[67]))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(hO+base.I32_trunc_sat_f64_u(mg)+q)+4)))
	cC = hP
	goto q
aq:
	hU = 0
	ag = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn8835(m, a3, 1)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	hV = *(*int32)(unsafe.Add(a, _consts[70]))
	mh = *(*float64)(unsafe.Add(a, _consts[71]))
	cE = hV<<3 + base.I32_trunc_sat_f64_u(mh)
	cF = 2147483647
	if uint32(cE) < uint32(cF) {
		goto bt
	}
	cG = cF
bu:
	cH = ah + cG
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(cH))) = j
	hW = 0
	hX = *(*int32)(unsafe.Add(a, _consts[70]))
	a4 = 1
	*(*int32)(unsafe.Add(a, _consts[70])) = hX + a4
	hY = *(*int32)(unsafe.Add(a, _consts[65]))
	cI = Fn9247(m, ag, a4, base.B2i32(hY&144 == hW))
	a = m.M
	if a4 < cI {
		goto D
	}
	mi = *(*float64)(unsafe.Add(a, _consts[71]))
	cJ = ah + base.I32_trunc_sat_f64_u(mi) + ag<<3
	hZ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if hZ != j {
		goto D
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if h0 == j {
		goto bv
	}
D:
	h1 = 0
	cK = Fn8843(m, 2, h1)
	a = m.M
	mj = *(*float64)(unsafe.Add(a, _consts[72]))
	cL = ah + cK*24 + base.I32_trunc_sat_f64_u(mj)
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = ag
	cO = cK
	goto as
bt:
	cG = cE
	goto bu
bv:
	*(*int32)(unsafe.Add(a, _consts[70])) = ag
	cM = ah
	goto ar
bq:
	h6 = 0
	ai = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn8835(m, a5, 1)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	h7 = *(*int32)(unsafe.Add(a, _consts[70]))
	ml = *(*float64)(unsafe.Add(a, _consts[71]))
	cP = h7<<3 + base.I32_trunc_sat_f64_u(ml)
	cQ = 2147483647
	if uint32(cP) < uint32(cQ) {
		goto bw
	}
	cR = cQ
bx:
	cS = aj + cR
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(cS))) = F
	h8 = 0
	h9 = *(*int32)(unsafe.Add(a, _consts[70]))
	a6 = 1
	*(*int32)(unsafe.Add(a, _consts[70])) = h9 + a6
	ia = *(*int32)(unsafe.Add(a, _consts[65]))
	cT = Fn9247(m, ai, a6, base.B2i32(ia&144 == h8))
	a = m.M
	if a6 < cT {
		goto E
	}
	mm = *(*float64)(unsafe.Add(a, _consts[71]))
	cU = aj + base.I32_trunc_sat_f64_u(mm) + ai<<3
	ib = *(*int32)(unsafe.Add(a, uint32(cU)))
	if ib != F {
		goto E
	}
	ic = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if ic == F {
		goto by
	}
E:
	id = 0
	cV = Fn8843(m, 2, id)
	a = m.M
	mn = *(*float64)(unsafe.Add(a, _consts[72]))
	cW = aj + cV*24 + base.I32_trunc_sat_f64_u(mn)
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = ai
	cZ = cV
	goto bs
bw:
	cR = cP
	goto bx
by:
	*(*int32)(unsafe.Add(a, _consts[70])) = ai
	cX = aj
	goto br
bl:
	J = 107
	it = m.G0
	a9 = it - 16
	m.G0 = a9
	iu = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if iu&2 != 0 {
		goto bz
	}
	iv = *(*int32)(unsafe.Add(a, _consts[0]))
	dl = iv
bA:
	iE = 0
	dm = Fn8843(m, 1, iE)
	a = m.M
	mw = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(dl+dm*24+base.I32_trunc_sat_f64_u(mw))+4)) = J
	dn = dm
bB:
	m.G0 = a9 + 16
	d = dn
	goto a
bm:
	if a7 != 0 {
		goto bC
	}
	W = float64(8192)
bD:
	if base.F64_gt(W, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(W, float64(2.147483648e+09)) == 0 {
		goto F
	}
	c4 = base.I32_trunc_sat_f64_s(W)
bE:
	H = c4
bF:
	if H < c3 {
		H = H << 1
		goto bF
	}
	Fn8829(m, G, H)
	a = m.M
	lD = *(*int64)(unsafe.Add(a, uint32(G)+8))
	bD = *(*float64)(unsafe.Add(a, uint32(G)))
	fZ = *(*float64)(unsafe.Add(a, _consts[72]))
	if base.F64_eq(fZ, float64(0)) != 0 {
		goto G
	}
	c5 = r * 24
	if c5 == 0 {
		goto G
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, c6+base.I32_trunc_sat_f64_u(bD), c6+base.I32_trunc_sat_f64_u(fZ), c5)
G:
	*(*int64)(unsafe.Add(a, _consts[76])) = lD
	in = 0
	*(*float64)(unsafe.Add(a, _consts[72])) = bD
	*(*int32)(unsafe.Add(a, _consts[75])) = H
	f0 = bD
	goto bn
F:
	im = Fn10005(m, W)
	a = m.M
	c4 = im
	goto bE
bC:
	W = base.F64_convert_i32_s(a7)
	goto bD
bo:
	c9 = c7
	goto bp
bz:
	iw = 0
	ak = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn8835(m, a9, 1)
	a = m.M
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	ix = *(*int32)(unsafe.Add(a, _consts[70]))
	mt = *(*float64)(unsafe.Add(a, _consts[71]))
	dd = ix<<3 + base.I32_trunc_sat_f64_u(mt)
	de = 2147483647
	if uint32(dd) < uint32(de) {
		goto bG
	}
	df = de
bH:
	dg = al + df
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(dg))) = J
	iy = 0
	iz = *(*int32)(unsafe.Add(a, _consts[70]))
	ba = 1
	*(*int32)(unsafe.Add(a, _consts[70])) = iz + ba
	iA = *(*int32)(unsafe.Add(a, _consts[65]))
	dh = Fn9247(m, ak, ba, base.B2i32(iA&144 == iy))
	a = m.M
	if ba < dh {
		goto H
	}
	mu = *(*float64)(unsafe.Add(a, _consts[71]))
	di = al + base.I32_trunc_sat_f64_u(mu) + ak<<3
	iB = *(*int32)(unsafe.Add(a, uint32(di)))
	if iB != J {
		goto H
	}
	iC = *(*int32)(unsafe.Add(a, uint32(di)+4))
	if iC == J {
		goto bI
	}
H:
	iD = 0
	dj = Fn8843(m, 2, iD)
	a = m.M
	mv = *(*float64)(unsafe.Add(a, _consts[72]))
	dk = al + dj*24 + base.I32_trunc_sat_f64_u(mv)
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = ak
	dn = dj
	goto bB
bG:
	df = dd
	goto bH
bI:
	*(*int32)(unsafe.Add(a, _consts[70])) = ak
	dl = al
	goto bA
ba:
	kq = *(*int32)(unsafe.Add(a, _consts[64]))
	if kq <= K {
		goto I
	}
	kr = *(*int32)(unsafe.Add(a, _consts[64]))
	if kr <= K {
		eZ = -1
		goto J
	}
	m7 = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(m7, float64(0)) != 0 {
		goto bJ
	}
	ks = 0
	kt = *(*int32)(unsafe.Add(a, _consts[0]))
	m8 = *(*float64)(unsafe.Add(a, _consts[67]))
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(kt+base.I32_trunc_sat_f64_u(m8)+K<<1)+4)))
	bt = ku
bK:
	if uint32(bt&-33+-91) < 4294967270 {
		goto I
	}
	ky = 0
	e0 = 2
	*(*int32)(unsafe.Add(a, _consts[63])) = am + e0
	T = bt & 31
	kz = m.G0
	bu = kz - 16
	m.G0 = bu
	kA = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if kA&e0 != 0 {
		goto bL
	}
	kB = *(*int32)(unsafe.Add(a, _consts[0]))
	e9 = kB
bM:
	kK = 0
	fa = Fn8843(m, 1, kK)
	a = m.M
	nd = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(e9+fa*24+base.I32_trunc_sat_f64_u(nd))+4)) = T
	fb = fa
bN:
	m.G0 = bu + 16
	d = fb
	goto a
a7:
	t = Fn8928(m, 117)
	a = m.M
	if t < 0 {
		goto bO
	}
	j2 = m.G0
	bp = j2 - 16
	m.G0 = bp
	j3 = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if j3&2 != 0 {
		goto bP
	}
	j4 = *(*int32)(unsafe.Add(a, _consts[0]))
	eL = j4
bQ:
	kd = 0
	eM = Fn8843(m, 1, kd)
	a = m.M
	m2 = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(eL+eM*24+base.I32_trunc_sat_f64_u(m2))+4)) = t
	eN = eM
bR:
	m.G0 = bp + 16
	d = eN
	goto a
a9:
	s = Fn8928(m, 120)
	a = m.M
	if s < 0 {
		goto bS
	}
	jE = m.G0
	bl = jE - 16
	m.G0 = bl
	jF = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if jF&2 != 0 {
		goto bT
	}
	jG = *(*int32)(unsafe.Add(a, _consts[0]))
	ep = jG
bU:
	jP = 0
	eq = Fn8843(m, 1, jP)
	a = m.M
	mU = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(ep+eq*24+base.I32_trunc_sat_f64_u(mU))+4)) = s
	er = eq
bV:
	m.G0 = bl + 16
	d = er
	goto a
bb:
	Q = 12
	js = m.G0
	bj = js - 16
	m.G0 = bj
	jt = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if jt&2 != 0 {
		goto bW
	}
	ju = *(*int32)(unsafe.Add(a, _consts[0]))
	ee = ju
bX:
	jD = 0
	ef = Fn8843(m, 1, jD)
	a = m.M
	mQ = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(ee+ef*24+base.I32_trunc_sat_f64_u(mQ))+4)) = Q
	eg = ef
bY:
	m.G0 = bj + 16
	d = eg
	goto a
a8:
	P = 11
	jg = m.G0
	bh = jg - 16
	m.G0 = bh
	jh = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if jh&2 != 0 {
		goto bZ
	}
	ji = *(*int32)(unsafe.Add(a, _consts[0]))
	d3 = ji
b0:
	jr = 0
	d4 = Fn8843(m, 1, jr)
	a = m.M
	mM = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(d3+d4*24+base.I32_trunc_sat_f64_u(mM))+4)) = P
	d5 = d4
b1:
	m.G0 = bh + 16
	d = d5
	goto a
a6:
	O = 9
	i4 = m.G0
	bf = i4 - 16
	m.G0 = bf
	i5 = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if i5&2 != 0 {
		goto b2
	}
	i6 = *(*int32)(unsafe.Add(a, _consts[0]))
	dS = i6
b3:
	jf = 0
	dT = Fn8843(m, 1, jf)
	a = m.M
	mI = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(dS+dT*24+base.I32_trunc_sat_f64_u(mI))+4)) = O
	dU = dT
b4:
	m.G0 = bf + 16
	d = dU
	goto a
a5:
	N = 13
	iS = m.G0
	bd = iS - 16
	m.G0 = bd
	iT = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if iT&2 != 0 {
		goto b5
	}
	iU = *(*int32)(unsafe.Add(a, _consts[0]))
	dH = iU
b6:
	i3 = 0
	dI = Fn8843(m, 1, i3)
	a = m.M
	mE = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(dH+dI*24+base.I32_trunc_sat_f64_u(mE))+4)) = N
	dJ = dI
b7:
	m.G0 = bd + 16
	d = dJ
	goto a
a3:
	L = 10
	iG = m.G0
	bb = iG - 16
	m.G0 = bb
	iH = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if iH&2 != 0 {
		goto b8
	}
	iI = *(*int32)(unsafe.Add(a, _consts[0]))
	dw = iI
b9:
	iR = 0
	dx = Fn8843(m, 1, iR)
	a = m.M
	mA = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(dw+dx*24+base.I32_trunc_sat_f64_u(mA))+4)) = L
	dy = dx
ca:
	m.G0 = bb + 16
	d = dy
	goto a
b8:
	iJ = 0
	an = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn8835(m, bb, 1)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	iK = *(*int32)(unsafe.Add(a, _consts[70]))
	mx = *(*float64)(unsafe.Add(a, _consts[71]))
	do = iK<<3 + base.I32_trunc_sat_f64_u(mx)
	dp = 2147483647
	if uint32(do) < uint32(dp) {
		goto cb
	}
	dq = dp
cc:
	dr = ao + dq
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(dr))) = L
	iL = 0
	iM = *(*int32)(unsafe.Add(a, _consts[70]))
	bc = 1
	*(*int32)(unsafe.Add(a, _consts[70])) = iM + bc
	iN = *(*int32)(unsafe.Add(a, _consts[65]))
	ds = Fn9247(m, an, bc, base.B2i32(iN&144 == iL))
	a = m.M
	if bc < ds {
		goto K
	}
	my = *(*float64)(unsafe.Add(a, _consts[71]))
	dt = ao + base.I32_trunc_sat_f64_u(my) + an<<3
	iO = *(*int32)(unsafe.Add(a, uint32(dt)))
	if iO != L {
		goto K
	}
	iP = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	if iP == L {
		goto cd
	}
K:
	iQ = 0
	du = Fn8843(m, 2, iQ)
	a = m.M
	mz = *(*float64)(unsafe.Add(a, _consts[72]))
	dv = ao + du*24 + base.I32_trunc_sat_f64_u(mz)
	*(*int32)(unsafe.Add(a, uint32(dv)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = an
	dy = du
	goto ca
cb:
	dq = do
	goto cc
cd:
	*(*int32)(unsafe.Add(a, _consts[70])) = an
	dw = ao
	goto b9
b5:
	iV = 0
	ap = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn8835(m, bd, 1)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	iW = *(*int32)(unsafe.Add(a, _consts[70]))
	mB = *(*float64)(unsafe.Add(a, _consts[71]))
	dz = iW<<3 + base.I32_trunc_sat_f64_u(mB)
	dA = 2147483647
	if uint32(dz) < uint32(dA) {
		goto ce
	}
	dB = dA
cf:
	dC = aq + dB
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(dC))) = N
	iX = 0
	iY = *(*int32)(unsafe.Add(a, _consts[70]))
	be = 1
	*(*int32)(unsafe.Add(a, _consts[70])) = iY + be
	iZ = *(*int32)(unsafe.Add(a, _consts[65]))
	dD = Fn9247(m, ap, be, base.B2i32(iZ&144 == iX))
	a = m.M
	if be < dD {
		goto L
	}
	mC = *(*float64)(unsafe.Add(a, _consts[71]))
	dE = aq + base.I32_trunc_sat_f64_u(mC) + ap<<3
	i0 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if i0 != N {
		goto L
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if i1 == N {
		goto cg
	}
L:
	i2 = 0
	dF = Fn8843(m, 2, i2)
	a = m.M
	mD = *(*float64)(unsafe.Add(a, _consts[72]))
	dG = aq + dF*24 + base.I32_trunc_sat_f64_u(mD)
	*(*int32)(unsafe.Add(a, uint32(dG)+8)) = dD
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = ap
	dJ = dF
	goto b7
ce:
	dB = dz
	goto cf
cg:
	*(*int32)(unsafe.Add(a, _consts[70])) = ap
	dH = aq
	goto b6
b2:
	i7 = 0
	ar = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn8835(m, bf, 1)
	a = m.M
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	i8 = *(*int32)(unsafe.Add(a, _consts[70]))
	mF = *(*float64)(unsafe.Add(a, _consts[71]))
	dK = i8<<3 + base.I32_trunc_sat_f64_u(mF)
	dL = 2147483647
	if uint32(dK) < uint32(dL) {
		goto ch
	}
	dM = dL
ci:
	dN = as + dM
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(dN))) = O
	i9 = 0
	ja = *(*int32)(unsafe.Add(a, _consts[70]))
	bg = 1
	*(*int32)(unsafe.Add(a, _consts[70])) = ja + bg
	jb = *(*int32)(unsafe.Add(a, _consts[65]))
	dO = Fn9247(m, ar, bg, base.B2i32(jb&144 == i9))
	a = m.M
	if bg < dO {
		goto M
	}
	mG = *(*float64)(unsafe.Add(a, _consts[71]))
	dP = as + base.I32_trunc_sat_f64_u(mG) + ar<<3
	jc = *(*int32)(unsafe.Add(a, uint32(dP)))
	if jc != O {
		goto M
	}
	jd = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if jd == O {
		goto cj
	}
M:
	je = 0
	dQ = Fn8843(m, 2, je)
	a = m.M
	mH = *(*float64)(unsafe.Add(a, _consts[72]))
	dR = as + dQ*24 + base.I32_trunc_sat_f64_u(mH)
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = dO
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = ar
	dU = dQ
	goto b4
ch:
	dM = dK
	goto ci
cj:
	*(*int32)(unsafe.Add(a, _consts[70])) = ar
	dS = as
	goto b3
bZ:
	jj = 0
	at = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn8835(m, bh, 1)
	a = m.M
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	jk = *(*int32)(unsafe.Add(a, _consts[70]))
	mJ = *(*float64)(unsafe.Add(a, _consts[71]))
	dV = jk<<3 + base.I32_trunc_sat_f64_u(mJ)
	dW = 2147483647
	if uint32(dV) < uint32(dW) {
		goto ck
	}
	dX = dW
cl:
	dY = au + dX
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(dY))) = P
	jl = 0
	jm = *(*int32)(unsafe.Add(a, _consts[70]))
	bi = 1
	*(*int32)(unsafe.Add(a, _consts[70])) = jm + bi
	jn = *(*int32)(unsafe.Add(a, _consts[65]))
	dZ = Fn9247(m, at, bi, base.B2i32(jn&144 == jl))
	a = m.M
	if bi < dZ {
		goto N
	}
	mK = *(*float64)(unsafe.Add(a, _consts[71]))
	d0 = au + base.I32_trunc_sat_f64_u(mK) + at<<3
	jo = *(*int32)(unsafe.Add(a, uint32(d0)))
	if jo != P {
		goto N
	}
	jp = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if jp == P {
		goto cm
	}
N:
	jq = 0
	d1 = Fn8843(m, 2, jq)
	a = m.M
	mL = *(*float64)(unsafe.Add(a, _consts[72]))
	d2 = au + d1*24 + base.I32_trunc_sat_f64_u(mL)
	*(*int32)(unsafe.Add(a, uint32(d2)+8)) = dZ
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = at
	d5 = d1
	goto b1
ck:
	dX = dV
	goto cl
cm:
	*(*int32)(unsafe.Add(a, _consts[70])) = at
	d3 = au
	goto b0
bW:
	jv = 0
	av = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn8835(m, bj, 1)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	jw = *(*int32)(unsafe.Add(a, _consts[70]))
	mN = *(*float64)(unsafe.Add(a, _consts[71]))
	d6 = jw<<3 + base.I32_trunc_sat_f64_u(mN)
	d7 = 2147483647
	if uint32(d6) < uint32(d7) {
		goto cn
	}
	d8 = d7
co:
	d9 = aw + d8
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d9))) = Q
	jx = 0
	jy = *(*int32)(unsafe.Add(a, _consts[70]))
	bk = 1
	*(*int32)(unsafe.Add(a, _consts[70])) = jy + bk
	jz = *(*int32)(unsafe.Add(a, _consts[65]))
	ea = Fn9247(m, av, bk, base.B2i32(jz&144 == jx))
	a = m.M
	if bk < ea {
		goto O
	}
	mO = *(*float64)(unsafe.Add(a, _consts[71]))
	eb = aw + base.I32_trunc_sat_f64_u(mO) + av<<3
	jA = *(*int32)(unsafe.Add(a, uint32(eb)))
	if jA != Q {
		goto O
	}
	jB = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	if jB == Q {
		goto cp
	}
O:
	jC = 0
	ec = Fn8843(m, 2, jC)
	a = m.M
	mP = *(*float64)(unsafe.Add(a, _consts[72]))
	ed = aw + ec*24 + base.I32_trunc_sat_f64_u(mP)
	*(*int32)(unsafe.Add(a, uint32(ed)+8)) = ea
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = av
	eg = ec
	goto bY
cn:
	d8 = d6
	goto co
cp:
	*(*int32)(unsafe.Add(a, _consts[70])) = av
	ee = aw
	goto bX
bS:
	if l|g != 0 {
		goto ag
	}
	R = 120
	jQ = m.G0
	bn = jQ - 16
	m.G0 = bn
	jR = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if jR&2 != 0 {
		goto cq
	}
	jS = *(*int32)(unsafe.Add(a, _consts[0]))
	eA = jS
cr:
	j1 = 0
	eB = Fn8843(m, 1, j1)
	a = m.M
	mY = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(eA+eB*24+base.I32_trunc_sat_f64_u(mY))+4)) = R
	eC = eB
cs:
	m.G0 = bn + 16
	d = eC
	goto a
bT:
	jH = 0
	ax = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn8835(m, bl, 1)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	jI = *(*int32)(unsafe.Add(a, _consts[70]))
	mR = *(*float64)(unsafe.Add(a, _consts[71]))
	eh = jI<<3 + base.I32_trunc_sat_f64_u(mR)
	ei = 2147483647
	if uint32(eh) < uint32(ei) {
		goto ct
	}
	ej = ei
cu:
	ek = ay + ej
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(ek))) = s
	jJ = 0
	jK = *(*int32)(unsafe.Add(a, _consts[70]))
	bm = 1
	*(*int32)(unsafe.Add(a, _consts[70])) = jK + bm
	jL = *(*int32)(unsafe.Add(a, _consts[65]))
	el = Fn9247(m, ax, bm, base.B2i32(jL&144 == jJ))
	a = m.M
	if bm < el {
		goto P
	}
	mS = *(*float64)(unsafe.Add(a, _consts[71]))
	em = ay + base.I32_trunc_sat_f64_u(mS) + ax<<3
	jM = *(*int32)(unsafe.Add(a, uint32(em)))
	if jM != s {
		goto P
	}
	jN = *(*int32)(unsafe.Add(a, uint32(em)+4))
	if jN == s {
		goto cv
	}
P:
	jO = 0
	en = Fn8843(m, 2, jO)
	a = m.M
	mT = *(*float64)(unsafe.Add(a, _consts[72]))
	eo = ay + en*24 + base.I32_trunc_sat_f64_u(mT)
	*(*int32)(unsafe.Add(a, uint32(eo)+8)) = el
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = ax
	er = en
	goto bV
ct:
	ej = eh
	goto cu
cv:
	*(*int32)(unsafe.Add(a, _consts[70])) = ax
	ep = ay
	goto bU
cq:
	jT = 0
	az = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn8835(m, bn, 1)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	jU = *(*int32)(unsafe.Add(a, _consts[70]))
	mV = *(*float64)(unsafe.Add(a, _consts[71]))
	es = jU<<3 + base.I32_trunc_sat_f64_u(mV)
	et = 2147483647
	if uint32(es) < uint32(et) {
		goto cw
	}
	eu = et
cx:
	ev = aA + eu
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(ev))) = R
	jV = 0
	jW = *(*int32)(unsafe.Add(a, _consts[70]))
	bo = 1
	*(*int32)(unsafe.Add(a, _consts[70])) = jW + bo
	jX = *(*int32)(unsafe.Add(a, _consts[65]))
	ew = Fn9247(m, az, bo, base.B2i32(jX&144 == jV))
	a = m.M
	if bo < ew {
		goto Q
	}
	mW = *(*float64)(unsafe.Add(a, _consts[71]))
	ex = aA + base.I32_trunc_sat_f64_u(mW) + az<<3
	jY = *(*int32)(unsafe.Add(a, uint32(ex)))
	if jY != R {
		goto Q
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	if jZ == R {
		goto cy
	}
Q:
	j0 = 0
	ey = Fn8843(m, 2, j0)
	a = m.M
	mX = *(*float64)(unsafe.Add(a, _consts[72]))
	ez = aA + ey*24 + base.I32_trunc_sat_f64_u(mX)
	*(*int32)(unsafe.Add(a, uint32(ez)+8)) = ew
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = az
	eC = ey
	goto cs
cw:
	eu = es
	goto cx
cy:
	*(*int32)(unsafe.Add(a, _consts[70])) = az
	eA = aA
	goto cr
bO:
	if l|g != 0 {
		goto af
	}
	S = 117
	ke = m.G0
	br = ke - 16
	m.G0 = br
	kf = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if kf&2 != 0 {
		goto cz
	}
	kg = *(*int32)(unsafe.Add(a, _consts[0]))
	eW = kg
cA:
	kp = 0
	eX = Fn8843(m, 1, kp)
	a = m.M
	m6 = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(eW+eX*24+base.I32_trunc_sat_f64_u(m6))+4)) = S
	eY = eX
cB:
	m.G0 = br + 16
	d = eY
	goto a
bP:
	j5 = 0
	aB = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn8835(m, bp, 1)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	j6 = *(*int32)(unsafe.Add(a, _consts[70]))
	mZ = *(*float64)(unsafe.Add(a, _consts[71]))
	eD = j6<<3 + base.I32_trunc_sat_f64_u(mZ)
	eE = 2147483647
	if uint32(eD) < uint32(eE) {
		goto cC
	}
	eF = eE
cD:
	eG = aC + eF
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(eG))) = t
	j7 = 0
	j8 = *(*int32)(unsafe.Add(a, _consts[70]))
	bq = 1
	*(*int32)(unsafe.Add(a, _consts[70])) = j8 + bq
	j9 = *(*int32)(unsafe.Add(a, _consts[65]))
	eH = Fn9247(m, aB, bq, base.B2i32(j9&144 == j7))
	a = m.M
	if bq < eH {
		goto R
	}
	m0 = *(*float64)(unsafe.Add(a, _consts[71]))
	eI = aC + base.I32_trunc_sat_f64_u(m0) + aB<<3
	ka = *(*int32)(unsafe.Add(a, uint32(eI)))
	if ka != t {
		goto R
	}
	kb = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	if kb == t {
		goto cE
	}
R:
	kc = 0
	eJ = Fn8843(m, 2, kc)
	a = m.M
	m1 = *(*float64)(unsafe.Add(a, _consts[72]))
	eK = aC + eJ*24 + base.I32_trunc_sat_f64_u(m1)
	*(*int32)(unsafe.Add(a, uint32(eK)+8)) = eH
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = aB
	eN = eJ
	goto bR
cC:
	eF = eD
	goto cD
cE:
	*(*int32)(unsafe.Add(a, _consts[70])) = aB
	eL = aC
	goto bQ
cz:
	kh = 0
	aD = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn8835(m, br, 1)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	ki = *(*int32)(unsafe.Add(a, _consts[70]))
	m3 = *(*float64)(unsafe.Add(a, _consts[71]))
	eO = ki<<3 + base.I32_trunc_sat_f64_u(m3)
	eP = 2147483647
	if uint32(eO) < uint32(eP) {
		goto cF
	}
	eQ = eP
cG:
	eR = aE + eQ
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(eR))) = S
	kj = 0
	kk = *(*int32)(unsafe.Add(a, _consts[70]))
	bs = 1
	*(*int32)(unsafe.Add(a, _consts[70])) = kk + bs
	kl = *(*int32)(unsafe.Add(a, _consts[65]))
	eS = Fn9247(m, aD, bs, base.B2i32(kl&144 == kj))
	a = m.M
	if bs < eS {
		goto S
	}
	m4 = *(*float64)(unsafe.Add(a, _consts[71]))
	eT = aE + base.I32_trunc_sat_f64_u(m4) + aD<<3
	km = *(*int32)(unsafe.Add(a, uint32(eT)))
	if km != S {
		goto S
	}
	kn = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	if kn == S {
		goto cH
	}
S:
	ko = 0
	eU = Fn8843(m, 2, ko)
	a = m.M
	m5 = *(*float64)(unsafe.Add(a, _consts[72]))
	eV = aE + eU*24 + base.I32_trunc_sat_f64_u(m5)
	*(*int32)(unsafe.Add(a, uint32(eV)+8)) = eS
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = aD
	eY = eU
	goto cB
cF:
	eQ = eO
	goto cG
cH:
	*(*int32)(unsafe.Add(a, _consts[70])) = aD
	eW = aE
	goto cA
I:
	if l|g != 0 {
		goto ae
	}
	kL = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = am
	U = 92
	kM = m.G0
	bw = kM - 16
	m.G0 = bw
	kN = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if kN&2 != 0 {
		goto cI
	}
	kO = *(*int32)(unsafe.Add(a, _consts[0]))
	fk = kO
cJ:
	kX = 0
	fl = Fn8843(m, 1, kX)
	a = m.M
	nh = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(fk+fl*24+base.I32_trunc_sat_f64_u(nh))+4)) = U
	fm = fl
cK:
	m.G0 = bw + 16
	d = fm
	goto a
J:
	bt = eZ
	goto bK
bJ:
	kv = 0
	kw = *(*int32)(unsafe.Add(a, _consts[0]))
	m9 = *(*float64)(unsafe.Add(a, _consts[67]))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(kw+base.I32_trunc_sat_f64_u(m9)+K)+4)))
	eZ = kx
	goto J
bL:
	kC = 0
	aF = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn8835(m, bu, 1)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	kD = *(*int32)(unsafe.Add(a, _consts[70]))
	na = *(*float64)(unsafe.Add(a, _consts[71]))
	e1 = kD<<3 + base.I32_trunc_sat_f64_u(na)
	e2 = 2147483647
	if uint32(e1) < uint32(e2) {
		goto cL
	}
	e3 = e2
cM:
	e4 = aG + e3
	*(*int32)(unsafe.Add(a, uint32(e4)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(e4))) = T
	kE = 0
	kF = *(*int32)(unsafe.Add(a, _consts[70]))
	bv = 1
	*(*int32)(unsafe.Add(a, _consts[70])) = kF + bv
	kG = *(*int32)(unsafe.Add(a, _consts[65]))
	e5 = Fn9247(m, aF, bv, base.B2i32(kG&144 == kE))
	a = m.M
	if bv < e5 {
		goto T
	}
	nb = *(*float64)(unsafe.Add(a, _consts[71]))
	e6 = aG + base.I32_trunc_sat_f64_u(nb) + aF<<3
	kH = *(*int32)(unsafe.Add(a, uint32(e6)))
	if kH != T {
		goto T
	}
	kI = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	if kI == T {
		goto cN
	}
T:
	kJ = 0
	e7 = Fn8843(m, 2, kJ)
	a = m.M
	nc = *(*float64)(unsafe.Add(a, _consts[72]))
	e8 = aG + e7*24 + base.I32_trunc_sat_f64_u(nc)
	*(*int32)(unsafe.Add(a, uint32(e8)+8)) = e5
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = aF
	fb = e7
	goto bN
cL:
	e3 = e1
	goto cM
cN:
	*(*int32)(unsafe.Add(a, _consts[70])) = aF
	e9 = aG
	goto bM
cI:
	kP = 0
	aH = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn8835(m, bw, 1)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	kQ = *(*int32)(unsafe.Add(a, _consts[70]))
	ne = *(*float64)(unsafe.Add(a, _consts[71]))
	fc = kQ<<3 + base.I32_trunc_sat_f64_u(ne)
	fd = 2147483647
	if uint32(fc) < uint32(fd) {
		goto cO
	}
	fe = fd
cP:
	ff = aI + fe
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(ff))) = U
	kR = 0
	kS = *(*int32)(unsafe.Add(a, _consts[70]))
	bx = 1
	*(*int32)(unsafe.Add(a, _consts[70])) = kS + bx
	kT = *(*int32)(unsafe.Add(a, _consts[65]))
	fg = Fn9247(m, aH, bx, base.B2i32(kT&144 == kR))
	a = m.M
	if bx < fg {
		goto U
	}
	nf = *(*float64)(unsafe.Add(a, _consts[71]))
	fh = aI + base.I32_trunc_sat_f64_u(nf) + aH<<3
	kU = *(*int32)(unsafe.Add(a, uint32(fh)))
	if kU != U {
		goto U
	}
	kV = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	if kV == U {
		goto cQ
	}
U:
	kW = 0
	fi = Fn8843(m, 2, kW)
	a = m.M
	ng = *(*float64)(unsafe.Add(a, _consts[72]))
	fj = aI + fi*24 + base.I32_trunc_sat_f64_u(ng)
	*(*int32)(unsafe.Add(a, uint32(fj)+8)) = fg
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = aH
	fm = fi
	goto cK
cO:
	fe = fc
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, _consts[70])) = aH
	fk = aI
	goto cJ
bd:
	fn = b + 352
	*(*int64)(unsafe.Add(a, uint32(fn)+8)) = 2
	fo = 3
	*(*float64)(unsafe.Add(a, uint32(fn))) = base.F64_convert_i32_u((base.B2i32(c == 126) | (base.B2i32(c == 96) | (base.B2i32(c == 94) | (base.B2i32(uint32(c+-58) < 7) | (base.B2i32(c == 46) | (base.B2i32(uint32(c+-36) < uint32(fo)) | base.B2i32(uint32(c+-42) < uint32(fo)) | base.B2i32(c&-3 == 33))))))) & 1)
	ni = *(*float64)(unsafe.Add(a, uint32(b)+352))
	f1 = ni
	goto be
bf:
	k3 = 0
	k4 = *(*int32)(unsafe.Add(a, _consts[0]))
	nm = *(*float64)(unsafe.Add(a, _consts[67]))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(k4+base.I32_trunc_sat_f64_u(nm)+u)+4)))
	k = k5
	goto B
bg:
	lb = 0
	lc = *(*int32)(unsafe.Add(a, _consts[0]))
	np = *(*float64)(unsafe.Add(a, _consts[67]))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(lc+base.I32_trunc_sat_f64_u(np)+by)+4)))
	bz = ld
	goto bh
bi:
	lk = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn8835(m, bA, 1)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	ll = *(*int32)(unsafe.Add(a, _consts[70]))
	nq = *(*float64)(unsafe.Add(a, _consts[71]))
	fr = ll<<3 + base.I32_trunc_sat_f64_u(nq)
	fs = 2147483647
	if uint32(fr) < uint32(fs) {
		goto cR
	}
	ft = fs
cS:
	fu = aK + ft
	*(*int32)(unsafe.Add(a, uint32(fu)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(fu))) = h
	lm = 0
	ln = *(*int32)(unsafe.Add(a, _consts[70]))
	bB = 1
	*(*int32)(unsafe.Add(a, _consts[70])) = ln + bB
	lo = *(*int32)(unsafe.Add(a, _consts[65]))
	fv = Fn9247(m, aJ, bB, base.B2i32(lo&144 == lm))
	a = m.M
	if bB < fv {
		goto V
	}
	nr = *(*float64)(unsafe.Add(a, _consts[71]))
	fw = aK + base.I32_trunc_sat_f64_u(nr) + aJ<<3
	lp = *(*int32)(unsafe.Add(a, uint32(fw)))
	if lp != h {
		goto V
	}
	lq = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	if lq == h {
		goto cT
	}
V:
	lr = 0
	fx = Fn8843(m, 2, lr)
	a = m.M
	ns = *(*float64)(unsafe.Add(a, _consts[72]))
	fy = aK + fx*24 + base.I32_trunc_sat_f64_u(ns)
	*(*int32)(unsafe.Add(a, uint32(fy)+8)) = fv
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = aJ
	fB = fx
	goto bk
cR:
	ft = fr
	goto cS
cT:
	*(*int32)(unsafe.Add(a, _consts[70])) = aJ
	fz = aK
	goto bj
}
func Fn9808(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var G, a, H, I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, f, g, c, h, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var d, ai, aj, ak, al, i, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, j, k, l, n, aU, aV, o, p int64
	var aW, aX, aY, aZ, q, r, a0, a1, a2, a3, s, t, a4, a5, a6, a7 int64
	var a8, a9, u, ba, bb, bc, bd, be, bf, bg, bh, bi, v, w, x, bj int64
	var bk, bl, bm, bn, bo, bp, bq, y, z, A, B, br, bs, bt, bu, C int64
	var D, e, bv, bw, bx, by int64
	var E, F, bz, bA, bB, bC, bD, bE, bF float64
	G = m.G0
	a = G - 2912
	m.G0 = a
	if 33030144 <= uint32(a+864) {
		goto b
	}
	H = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(H-(a+864)) < 131073 {
		goto b
	}
	Fn8678(m, a+864)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = d
	ai = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aj
	Fn10157(m, a+832, a+576, 1140976, 6341784)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = al
	Fn9691(m, a+848, a+560)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if 1 < uint64(i+-1) {
		goto f
	}
	E = *(*float64)(unsafe.Add(b, uint32(l2)))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto c
	}
d:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aD
	Fn10157(m, a+800, a+432, 1110288, 6342072)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aH
	Fn10157(m, a+768, a+416, 1110392, 6342144)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aL
	Fn10157(m, a+736, a+400, 1110312, 6342216)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aR
	Fn9694(m, a+720, a+384, a+368, a+352)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aT
g:
	j = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = k
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = l
	n = 1
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = n
	Fn9878(m, a+720, a+336, a+320)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aV
	o = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = o
	p = 1
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = p
	aW = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aX
	Fn9878(m, a+720, a+304, a+288)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aZ
	q = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = q
	r = 1
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = r
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = a1
	Fn9878(m, a+784, a+272, a+256)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = a3
	Fn10157(m, a+720, a+240, 1110528, 6342288)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = s
	f = 4
	Fn9120(m, a+720, f)
	b = m.M
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = a5
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	bz = *(*float64)(unsafe.Add(b, uint32(a)+736))
	c = g + base.I32_trunc_sat_f64_u(bz)
	bA = *(*float64)(unsafe.Add(b, uint32(a)+832))
	*(*float64)(unsafe.Add(b, uint32(c)+24)) = bA
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*uint8)(unsafe.Add(b, uint32(c)+16)) = uint8(a6)
	bB = *(*float64)(unsafe.Add(b, uint32(a)+800))
	*(*float64)(unsafe.Add(b, uint32(c)+32)) = bB
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*uint8)(unsafe.Add(b, uint32(c)+17)) = uint8(a7)
	bC = *(*float64)(unsafe.Add(b, uint32(a)+784))
	*(*float64)(unsafe.Add(b, uint32(c)+40)) = bC
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*uint8)(unsafe.Add(b, uint32(c)+18)) = uint8(a8)
	bD = *(*float64)(unsafe.Add(b, uint32(a)+752))
	*(*float64)(unsafe.Add(b, uint32(c)+48)) = bD
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(a9)
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(f)
	h = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[80])))
	if h != 0 {
		goto h
	}
	Z = Fn10115(m, 1142216)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = base.F64_convert_i32_u(Z)
	u = 72
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = u
	ba = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bc
	Fn9394(m, a+720, a+224, 6330696, a+208)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
i:
	bd = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = be
	Fn9692(m, a+720, a+192)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bi
	Fn10157(m, a+720, a+176, 1140976, 6342360)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = v
	Fn9807(m, a+720, a+160)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = x
	bj = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+840))
	if bk != 1 {
		goto e
	}
	if x != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 1
	bE = *(*float64)(unsafe.Add(b, uint32(a)+832))
	bF = *(*float64)(unsafe.Add(b, uint32(a)+784))
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_add(bE, bF)
j:
	Fn9120(m, a+752, 2)
	b = m.M
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = y
	z = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = A
	B = 4698057638951256064
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = A
	Fn9303(m, a+640, a+112, a+96, 132808088)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bu
	Fn9306(m, a+720, a+80, a+64)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = 4698057638951256064
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = C
	D = 6
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = D
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(a))) = e
	bv = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = by
	Fn9697(m, l0, a+48, a+32, a+16, a)
	b = m.M
	ah = m.ExcPending
	if ah == 0 {
		m.G0 = a + 2912
		return
	}
a:
	return
c:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ap
	Fn10157(m, a+800, a+528, 1110288, 6341856)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = at
	Fn10157(m, a+768, a+512, 1110392, 6341928)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = av
	Fn10157(m, a+736, a+496, 1110312, 6342000)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aB
	Fn9806(m, a+832, a+480, a+464, a+448)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
f:
	if i == 0 {
		goto d
	}
	am = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = am
	an = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = an
	L = Fn10003(m, a+544)
	b = m.M
	if L == 0 {
		goto d
	}
	goto c
h:
	*(*uint16)(unsafe.Add(b, uint32(c)+6)) = uint16(h)
	goto i
e:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bo
	Fn9558(m, a+720, a+144, a+128)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bq
	goto j
}
func Fn9925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var at, b, au, av, y, aw, ax, ay, az, aA, aB, aC int32
	var c, aD, aE, z, aF, aG, aH, aI, A, B, C, D, E, aJ, o, F int64
	var G, H, I, aK, p, J, K, L, N, aL, q, O, P, Q, R, aM int64
	var r, S, T, U, V, aN, s, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, W, X, Y, Z, aa, a0, t, ab, ac, ad, ae, a1, u int64
	var af, ag, ah, ai, a2, v, aj, ak, al, am, a3, w, an, ao, ap, aq int64
	var a4, x, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var ar, as, d, e, f, g, h, i, j, k, l, n float64
	at = m.G0
	b = at - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(au-(b+400)) < 131073 {
		goto l
	}
	Fn8678(m, b+400)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 31 {
		goto z
	}
	if y != 12 {
		goto A
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	Fn8778(m, b+336, b+176)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(z+-1) {
		goto B
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+336))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto m
	}
n:
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	Fn8757(m, b+384, b+80, b+64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
C:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
o:
	m.G0 = b + 2448
	return
a:
	return
A:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	Fn10157(m, b+352, b+48, 3120, 6361664)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Y = X + -1
	if 3 < uint64(Y) {
		goto b
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto D
	}
	Z = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(Z) {
		goto E
	}
	aa = Z
F:
	t = aa
p:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	j = *(*float64)(unsafe.Add(a, uint32(l3)))
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ac = ab + -1
	if 3 < uint64(ac) {
		goto c
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto G
	}
	ad = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ad) {
		goto H
	}
	ae = ad
I:
	u = ae
q:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	k = *(*float64)(unsafe.Add(a, uint32(l4)))
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ag = af + -1
	if 3 < uint64(ag) {
		goto d
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto J
	}
	ah = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(ah) {
		goto K
	}
	ai = ah
L:
	v = ai
r:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ak = aj + -1
	if 3 < uint64(ak) {
		goto e
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto M
	}
	al = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(al) {
		goto N
	}
	am = al
O:
	w = am
s:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	n = *(*float64)(unsafe.Add(a, uint32(l6)))
	an = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ao = an + -1
	if 3 < uint64(ao) {
		goto f
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto P
	}
	ap = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ap) {
		goto Q
	}
	aq = ap
R:
	x = aq
t:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	Fn9895(m, l0, b+32, b+16, b, 5, b+224)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto o
z:
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	Fn8808(m, l0, b+208, b+192)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto o
m:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	Fn10157(m, b+368, b+144, 3120, 6355832)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = A
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C = B + -1
	if 3 < uint64(C) {
		goto g
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto S
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto T
	}
	E = D
U:
	o = E
u:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	G = F + -1
	if 3 < uint64(G) {
		goto h
	}
	switch base.I32_wrap_i64(G) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto V
	}
	H = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(H) {
		goto W
	}
	I = H
X:
	p = I
v:
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	K = J + -1
	if 3 < uint64(K) {
		goto i
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto Y
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto Z
	}
	N = L
aa:
	q = N
w:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	P = O + -1
	if 3 < uint64(P) {
		goto j
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ab
	}
	Q = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(Q) {
		goto ac
	}
	R = Q
ad:
	r = R
x:
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	h = *(*float64)(unsafe.Add(a, uint32(l6)))
	S = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	T = S + -1
	if 3 < uint64(T) {
		goto k
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ae
	}
	U = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(U) {
		goto af
	}
	V = U
ag:
	s = V
y:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	aP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	Fn9895(m, b+384, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto C
B:
	if z == 0 {
		goto n
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aw = Fn10003(m, b+160)
	a = m.M
	if aw == 0 {
		goto n
	}
	goto m
g:
	o = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto u
S:
	if base.F64_ge(d, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto g
	}
ah:
	aJ = Fn9997(m, d)
	a = m.M
	o = aJ
	goto u
T:
	E = 9221120237041090560
	goto U
h:
	p = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto v
V:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto h
	}
ai:
	aK = Fn9997(m, e)
	a = m.M
	p = aK
	goto v
W:
	I = 9221120237041090560
	goto X
i:
	q = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto w
Y:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto i
	}
aj:
	aL = Fn9997(m, f)
	a = m.M
	q = aL
	goto w
Z:
	N = 9221120237041090560
	goto aa
j:
	r = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto x
ab:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
ak:
	aM = Fn9997(m, g)
	a = m.M
	r = aM
	goto x
ac:
	R = 9221120237041090560
	goto ad
k:
	s = S<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto y
ae:
	if base.F64_ge(h, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto k
	}
al:
	aN = Fn9997(m, h)
	a = m.M
	s = aN
	goto y
af:
	V = 9221120237041090560
	goto ag
b:
	t = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto p
D:
	if base.F64_ge(i, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
am:
	a0 = Fn9997(m, i)
	a = m.M
	t = a0
	goto p
E:
	aa = 9221120237041090560
	goto F
c:
	u = ab<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto q
G:
	if base.F64_ge(j, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto c
	}
an:
	a1 = Fn9997(m, j)
	a = m.M
	u = a1
	goto q
H:
	ae = 9221120237041090560
	goto I
d:
	v = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto r
J:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ao
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto d
	}
ao:
	a2 = Fn9997(m, k)
	a = m.M
	v = a2
	goto r
K:
	ai = 9221120237041090560
	goto L
e:
	w = aj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto s
M:
	if base.F64_ge(l, float64(0)) == 0 {
		goto ap
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto e
	}
ap:
	a3 = Fn9997(m, l)
	a = m.M
	w = a3
	goto s
N:
	am = 9221120237041090560
	goto O
f:
	x = an<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
P:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto f
	}
aq:
	a4 = Fn9997(m, n)
	a = m.M
	x = a4
	goto t
Q:
	aq = 9221120237041090560
	goto R
}
