package p262

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p261"
	"unsafe"
)

func Fn80(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, al, b, B, s, f, C, am, an, t, c, h, ao, i, u, ap int32
	var D, E, F, aq, ar, G, j, as, k, v, at, H, I, J, au, l int32
	var av, aw, ax, K, L, ay, az, N, w, x, g, O, aA, aB, P, aC int32
	var Q, aD, R, S, d, e, T, aE, aF, aG, aH, U, V, n, aI, o int32
	var y, aJ, W, X, Y, aK, aL, aM, aN, aO, aP, aQ, Z, aa, z, ab int32
	var ac, aR, A, aS, aT, aU, aV int32
	var p, aW, aX, aY, aZ, ad, ae, a0, a1, a2, a3, a4, a5, af, a6, ag int64
	var ah, a7, a8, a9, ba, q, bb, bc, bd, be, ai, aj, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, ak int64
	var bw, bx, by, bz, bA, bB float64
	_, _, _ = az, aA, aG
	r = 0
	al = m.G0
	b = al - 2464
	m.G0 = b
	B = -1
	s = r
	f = r
	C = r
j:
	if B == 1 {
		d = s
		e = f
		T = C
		goto b
	}
	if 33030144 <= uint32(b+400) {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+400)) < 131073 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = f
	Fn8678(m, b+400)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aW == 7 {
		goto k
	}
	h = t
l:
	if h == 0 {
		i = t
		goto m
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ao
m:
	if i == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[2])))
	if int32(uint32(u)>>16) != i {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	D = c + ap
	E = u & 65535
	F = E << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	bx = *(*float64)(unsafe.Add(a, uint32(D+F+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = bx
n:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	Fn10157(m, b+352, b+144, 263400, 3536880)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	G = 0
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a2 == 7 {
		goto o
	}
	j = G
p:
	if j == 0 {
		k = G
		goto q
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = as
q:
	if k == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[3])))
	if int32(uint32(v)>>16) != k {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	H = c + at
	I = v & 65535
	J = I << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	bz = *(*float64)(unsafe.Add(a, uint32(H+J+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+296)) = bz
r:
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a6
	l = b + 376
	if base.I32_wrap_i64(af) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = l
	Fn10017(m, 42, 96824)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if aV != 2 {
		goto u
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
v:
	m.G0 = b + 2464
	return
a:
	aQ = int32(m.ExcTag)
	bt = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aQ == 0 {
		goto w
	}
	m.ExcPending = 1
x:
	return
b:
	if T != 0 {
		goto y
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = d
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn9881(m, b+248, b+80, b+64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 2
	aF = *(*int32)(unsafe.Add(a, _consts[4]))
	U = aF
z:
	V = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = U + -1
	bA = *(*float64)(unsafe.Add(a, uint32(l1)))
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bf == 7 {
		goto A
	}
	n = V
B:
	if n == 0 {
		o = V
		goto C
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = aI
C:
	if o == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[5])))
	if int32(uint32(y)>>16) != o {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	W = d + aJ
	X = y & 65535
	Y = X << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	bB = *(*float64)(unsafe.Add(a, uint32(W+Y+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+200)) = bB
D:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if aL != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = e
	Fn10017(m, 42, 96824)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto f
k:
	h = base.I32_trunc_sat_f64_u(bw)
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = f
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	Fn9162(m, b+312, b+160, 245536, 3536808)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto n
o:
	j = base.I32_trunc_sat_f64_u(by)
	goto p
e:
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = f
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	Fn9162(m, b+296, b+128, 245536, 3536952)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto r
s:
	ag = 2
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	ah = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn9166(m, b+280, b+112, 263400, b+96, 3537024, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = 0
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	L = K + 1
	*(*int32)(unsafe.Add(a, _consts[4])) = L
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	if K < ay {
		Q = L
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = l
	az = 0
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	if N <= w {
		O = w
		goto F
	}
	x = w
G:
	if x != 0 {
		goto H
	}
	g = 8
I:
	if g < N {
		x = g
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = g
	O = g
F:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[7]))
	P = Fn8674(m, aB, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[7])) = P
	if P != 0 {
		goto J
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = *(*int32)(unsafe.Add(a, _consts[7]))
	R = aD + Q*164 + -164
	S = b + 180
	if S == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	d = c
	e = l
	T = 0
	goto b
J:
	aC = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = aC
	goto h
H:
	g = x << 1
	goto I
K:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 1
	U = aH
	goto z
A:
	n = base.I32_trunc_sat_f64_u(bA)
	goto B
g:
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = e
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	Fn9162(m, b+200, b+48, 245536, 3537096)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = d
	bl = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	Fn9166(m, b+184, b+32, 263400, b+16, 3537168, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bq
	aO = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if aO != 1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = e
	br = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	Fn10015(m, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto f
w:
	Z = int32(bt)
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	z = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = b + 180
	ac = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ac == 0 {
		goto i
	}
	if ab == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if aR == ab {
		goto L
	}
	A = 0
M:
	if A != 0 {
		aS = *(*int32)(unsafe.Add(a, uint32(b)+2460))
		aT = *(*int32)(unsafe.Add(a, uint32(b)+2456))
		B = A
		s = aS
		f = aT
		C = aa
		goto j
	}
	Fn66(m, z, aa)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	A = ac
	goto M
u:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto v
}
func Fn170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, U, V, d, e, q, W, X, Y, r, g, Z, h, n, aa int32
	var s, t, u, ab, ac, ad, v, i, ae, j, o, af, w, x, y, ag int32
	var ah, ai, z, k, aj, l, p, ak, A, B, C, al, am, an, ao, ap int32
	var f int32
	var c, D, aq, ar, as, at, E, au, av, F, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, G, H, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var I, J, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, K, L, a0, a1 int64
	var a2, a3, N, a4, a5, O, a6, a7, a8, a9, ba, bb int64
	var bc, bd, P, Q, be, bf, bg, bh, bi, bj, R, S, bk float64
	T = m.G0
	b = T - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(U-(b+480)) < 131073 {
		goto c
	}
	Fn8678(m, b+480)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	bc = *(*float64)(unsafe.Add(a, uint32(e)+680))
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bc
	if D == c {
		goto j
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	q = 304
	Fn9166(m, b+448, b+q, q, b+288, 3013512, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	E = int64(*(*uint8)(unsafe.Add(a, uint32(e)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	bd = *(*float64)(unsafe.Add(a, uint32(e)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bd
	if E != 9 {
		goto k
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	Fn8778(m, b+336, b+192)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(F+-1) {
		goto l
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+336))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto d
	}
e:
	z = 0
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aW == 7 {
		goto m
	}
	k = z
n:
	if k == 0 {
		l = z
		goto o
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = aj
o:
	if l == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[10])))
	if int32(uint32(p)>>16) != l {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	A = d + ak
	B = p & 65535
	C = B << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aX
	bj = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bj
p:
	K = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = L
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	Fn8800(m, l0, b+64, b+48)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
q:
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a3
r:
	N = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(N+-1) {
		goto s
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+448))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto g
	}
	f = l3
b:
	ba = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	m.G0 = b + 2528
	return
a:
	return
j:
	Fn10017(m, 42, 96824)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	Fn10157(m, b+368, b+272, 97168, 6198936)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	v = 0
	bg = *(*float64)(unsafe.Add(a, uint32(l2)))
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aM == 7 {
		goto t
	}
	i = v
u:
	if i == 0 {
		j = v
		goto v
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = ae
v:
	if j == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[11])))
	if int32(uint32(o)>>16) != j {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	w = d + af
	x = o & 65535
	y = x << 3
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	bh = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bh
w:
	I = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	Fn9870(m, b+320, b+240, b+224, b+208)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aV
	goto r
d:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	Fn10157(m, b+416, b+160, 97168, 3013584)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	r = 0
	be = *(*float64)(unsafe.Add(a, uint32(l2)))
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aC == 7 {
		goto x
	}
	g = r
y:
	if g == 0 {
		h = r
		goto z
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = Z
z:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[12])))
	if int32(uint32(n)>>16) != h {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	s = d + aa
	t = n & 65535
	u = t << 3
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	bf = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bf
A:
	G = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = H
	aG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	Fn9870(m, l0, b+128, b+112, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto q
l:
	if F == 0 {
		goto e
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	X = Fn10003(m, b+176)
	a = m.M
	if X == 0 {
		goto e
	}
	goto d
x:
	g = base.I32_trunc_sat_f64_u(be)
	goto y
i:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	Fn9162(m, b+320, b+144, 45304, 3013656)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto A
t:
	i = base.I32_trunc_sat_f64_u(bg)
	goto u
h:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	Fn9162(m, b+320, b+256, 45304, 6199008)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto w
m:
	k = base.I32_trunc_sat_f64_u(bi)
	goto n
f:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	Fn9162(m, b+320, b+80, 45304, 3013728)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto p
g:
	O = int64(*(*uint8)(unsafe.Add(a, uint32(e)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = O
	bk = *(*float64)(unsafe.Add(a, uint32(e)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bk
	if O != 9 {
		goto B
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	Fn9604(m, b+400, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = b + 400
	goto b
s:
	if N == 0 {
		f = l3
		goto b
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	an = Fn10003(m, b+32)
	a = m.M
	if an == 0 {
		f = l3
		goto b
	}
	goto g
B:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	Fn10157(m, b+400, b+16, 304, 3013800)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = b + 400
	goto b
}
func Fn226(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var E, a, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab int32
	var c, ac, ad, g, ae, af, ag, ah, h, ai, aj, ak, al, d, am, an int64
	var ao, ap, aq, i, j, ar, as, at, au, e, f, k, l, av, aw, ax int64
	var ay, az, aA, n, aB, aC, aD, aE, o, p, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, q, r, aN, aO, aP, aQ, aR, aS, s, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, t int64
	var u, v, w, x, y, z, A, B, C, D float64
	E = m.G0
	a = E - 2736
	m.G0 = a
	if 33030144 <= uint32(a+688) {
		goto e
	}
	F = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(F-(a+688)) < 131073 {
		goto e
	}
	Fn8678(m, a+688)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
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
	ac = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ad
	Fn10157(m, a+672, a+464, 443848, 3847776)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+680))
	if 1 < uint64(g+-1) {
		goto k
	}
	u = *(*float64)(unsafe.Add(b, uint32(a)+672))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto f
	}
b:
	ap = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aq
	Fn10157(m, a+560, a+32, 268064, 3847992)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = i
	ar = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = ar
	as = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = as
	Fn9881(m, a+560, a+16, a)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	t = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(b, uint32(l0))) = t
	m.G0 = a + 2736
	return
a:
	return
g:
	at = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = at
	au = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = au
	Fn10157(m, a+560, a+368, 443848, 3848064)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	Fn10157(m, a+640, a+352, 444384, 3848136)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = k
	l = 4676504427908038656
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = l
	av = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	aA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = az
	Fn9876(m, a+544, a+336, a+320, a+304, a+288)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+552))
	if 1 < uint64(n+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(b, uint32(a)+544))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto h
	}
i:
	aJ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aK
	Fn10157(m, a+624, a+192, 443848, 3848280)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aM
	Fn10157(m, a+592, a+176, 444384, 3848352)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = q
	r = 4687712299685773312
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = r
	aN = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	aS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aR
	Fn9876(m, a+496, a+160, a+144, a+128, a+112)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+504))
	if 1 < uint64(s+-1) {
		goto m
	}
	C = *(*float64)(unsafe.Add(b, uint32(a)+496))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto d
	}
	goto c
f:
	ag = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ah
	Fn10157(m, a+656, a+432, 128016, 3847848)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+664))
	if 1 < uint64(h+-1) {
		goto n
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+656))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto j
	}
	goto b
k:
	if g == 0 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = af
	I = Fn10003(m, a+448)
	b = m.M
	if I == 0 {
		goto b
	}
	goto f
j:
	ak = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = al
	Fn10157(m, a+560, a+400, 128040, 3847920)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = d
	am = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = am
	if 1 < uint64(d+-1) {
		goto o
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+656))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto b
	}
	goto g
n:
	if h == 0 {
		goto b
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aj
	K = Fn10003(m, a+416)
	b = m.M
	if K == 0 {
		goto b
	}
	goto j
o:
	if d == 0 {
		goto b
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ao
	N = Fn10003(m, a+384)
	b = m.M
	if N != 0 {
		goto g
	}
	goto b
h:
	aD = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aE
	Fn10157(m, a+608, a+256, 241168, 3848208)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = o
	p = 4676504427908038656
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = p
	aF = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	aI = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aH
	Fn9870(m, a+560, a+240, a+224, a+208)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
l:
	if n == 0 {
		goto i
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aC
	T = Fn10003(m, a+272)
	b = m.M
	if T == 0 {
		goto i
	}
	goto h
d:
	aV = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aW
	Fn10157(m, a+576, a+80, 268064, 3848424)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = a0
	Fn9881(m, a+560, a+64, a+48)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
m:
	if s == 0 {
		goto c
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aU
	Z = Fn10003(m, a+96)
	b = m.M
	if Z == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn359(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ao, b, ap, aq, x, i, y, ar, z, A, c, B, n, as, at, au int32
	var C, av, aw, ax, ay, az, o, aA, D, j, aB, aC, E, k, F, G int32
	var p, aD, aE, g, H, I, aF, aG, aH, J, K, L, N, O, aI, P int32
	var Q, aJ, aK, aL, aM, aN int32
	var l, aO, aP, q, aQ, aR, e, aS, r, R, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, S, s, t, T, u, a8, a9 int64
	var U, ba, V, W, X, Y, Z, bb, bc, bd, be, aa, ab, bf, bg, bh int64
	var bi, ac, ad, bj, bk, bl, bm, ae, af, bn, bo, bp, bq, br, bs, v int64
	var bt, bu, bv, ag int64
	var d, bw, bx, ah, by, bz, ai, aj, bA, f, h, bB, bC, ak, w, al float64
	var am, an float64
	ao = m.G0
	b = ao - 2576
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ap-(b+512)) < 131073 {
		goto g
	}
	Fn8678(m, b+512)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
g:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aP
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = base.F64_gt(d, float64(-1)) & base.F64_lt(d, float64(4.294967296e+09))
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	y = base.I32_trunc_sat_f64_u(d)
h:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	Fn10157(m, b+464, b+352, 433376, 3728328)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if z != 72 {
		goto o
	}
	if q != 1 {
		goto d
	}
	if x != 0 {
		c = y
		goto p
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto q
	}
	A = 0
r:
	c = A
p:
	if 2147483646 < uint32(c) {
		goto i
	}
	if base.F64_ne(d, base.F64_convert_i32_u(c)) != 0 {
		goto i
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+464))
	B = base.I32_trunc_sat_f64_u(bw)
	n = i + B
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(as) <= uint32(c) {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(at) <= uint32(c) {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = *(*int64)(unsafe.Add(a, uint32(i+au+c<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto s
	}
	u = 1
j:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a9
	Fn10157(m, b+2560, b+224, 433376, 3728400)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = U
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ba
	V = U & 4294967295
	if base.I32_wrap_i64(u) != 1 {
		goto t
	}
	o = base.I32_wrap_i64(V)
	if o == 72 {
		goto u
	}
	if o == 81 {
		goto v
	}
	if o != 0 {
		goto w
	}
	Fn10017(m, 42, 96824)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
x:
	Fn10017(m, 42, 96824)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 2576
	return
b:
	br = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	Fn10157(m, b+480, b+16, 317016, 3728256)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	bt = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bt
	if 1 < uint64(v+-1) {
		goto z
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+480))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto h
	}
e:
	goto y
k:
	if T != 7 {
		u = t
		goto j
	}
	if base.I32_trunc_sat_f64_u(aj) == 0 {
		goto b
	}
	u = t
	goto j
l:
	if s == 0 {
		goto b
	}
	t = S
	T = s
	aj = ai
	goto k
f:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	bz = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	S = 1
	s = a7
	ai = bz
	goto l
d:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	Fn9878(m, b+2560, b+304, b+288)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	by = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	S = q
	s = a6
	ai = by
	goto l
o:
	if z&-129 != 67 {
		goto d
	}
	if q != 1 {
		goto d
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	Fn9060(m, b+2560, b+336, b+320)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto f
q:
	A = -1
	goto r
i:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	Fn9878(m, b+2560, b+272, b+256)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto f
c:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(B)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	aT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	Fn9424(m, b+2560, b+240, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto f
s:
	if e&4398046511104 == 0 {
		goto A
	}
	C = b + 2560
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	bx = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	r = aS
	ah = bx
B:
	if base.I32_wrap_i64(r) != 0 {
		t = 1
		T = r
		aj = ah
		goto k
	}
	goto c
A:
	r = int64(uint64(e)>>43) & 255
	ah = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto B
t:
	if V == 0 {
		goto x
	}
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ae
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	bn = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bp
	Fn9292(m, b+2560, b+208, b+192, b+176)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
w:
	ac = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	bj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	Fn9292(m, b+2560, b+64, b+48, b+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
v:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	ab = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aa
	Fn9062(m, b+400, b+160)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+400))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(h, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto m
	}
	k = base.I32_trunc_sat_f64_u(h)
C:
	if base.F64_ne(h, base.F64_convert_i32_u(k)) != 0 {
		goto b
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+464))
	F = i + base.I32_trunc_sat_f64_u(bB)
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != -1 {
		O = G
		goto D
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	p = b + 144
	aD = 0
	aE = m.G0
	g = aE - 16
	m.G0 = g
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = *(*float64)(unsafe.Add(a, uint32(p)))
	I = H + base.I32_trunc_sat_f64_u(bC)
	aF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(aF-aG+H)))
	if aH&2147483647 == 2147483646 {
		N = aD
		goto E
	}
	bh = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bi
	J = Fn9061(m, g)
	a = m.M
	K = 0
	if K < J {
		goto F
	}
	L = K
G:
	N = L
E:
	m.G0 = g + 16
	O = N
D:
	if uint32(O) <= uint32(k) {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
I:
	*(*uint8)(unsafe.Add(a, uint32(i+aI+k)+4)) = uint8(Q)
	goto b
u:
	bA = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if x != 0 {
		j = y
		goto J
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto K
	}
	D = 0
L:
	j = D
J:
	if 2147483646 < uint32(j) {
		goto n
	}
	if base.F64_ne(d, base.F64_convert_i32_u(j)) != 0 {
		goto n
	}
	W = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = W
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	Fn10112(m, base.I32_trunc_sat_f64_u(bA), j, b+80)
	a = m.M
	goto b
K:
	D = -1
	goto L
n:
	Y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Y
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Z
	bb = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	Fn9292(m, b+2560, b+128, b+112, b+96)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
m:
	if base.F64_gt(h, float64(0)) != 0 {
		goto M
	}
	E = 0
N:
	k = E
	goto C
M:
	E = -1
	goto N
F:
	L = J
	goto G
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		P = 0
		goto O
	}
	ak = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ak)), f)
	if base.F64_lt(w, float64(0)) != 0 {
		goto P
	}
	al = w
Q:
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(al))
O:
	Q = P
	goto I
P:
	al = base.F64_add(w, ak)
	goto Q
z:
	if v == 0 {
		goto e
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	aM = Fn10003(m, b)
	a = m.M
	if aM != 0 {
		goto h
	}
	goto e
	goto e
}
func Fn607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Q, b, R, S, s, T, U, V, W, X, t, e, u, f, v, Y int32
	var Z, aa, w, ab, x, g, k, ac, ad, y, ae, af, ag, ah, h, i int32
	var z, ai, aj, ak, A, B, al, am int32
	var c, l, an, ao, n, ap, aq, ar, as, C, D, at, j, E, au, av int64
	var aw, ax, ay, F, az, aA, aB, d, aC, o, G, aD, aE, p, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, H, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var I int64
	var bc, J, q, K, bd, L, be, N, O, bf, bg, P, bh, r float64
	Q = m.G0
	b = Q - 2576
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+512)) < 131073 {
		goto e
	}
	Fn8678(m, b+512)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if l == c {
		goto b
	}
	bc = *(*float64)(unsafe.Add(a, uint32(l4)))
	s = base.I32_trunc_sat_f64_u(bc)
	if l != 7 {
		goto i
	}
	if s == 0 {
		goto b
	}
i:
	if base.I32_wrap_i64(l) != 72 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(T+s)))
	q = base.F64_convert_i32_u(U)
k:
	K = float64(0)
	if base.F64_gt(q, K)|base.F64_lt(q, K) != 1 {
		goto b
	}
l:
	t = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10106(m, t, 2)
	a = m.M
	f = e + u
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	v = e + l1
	bd = *(*float64)(unsafe.Add(a, uint32(v)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 72
	L = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = L
	D = int64(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = D
	at = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	Fn10157(m, b+2560, b+304, 6328, 2944464)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = be
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	E = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	Fn9876(m, b+480, b+288, b+272, b+256, b+240)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(F+-1) {
		goto m
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+480))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto f
	}
g:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am == 0 {
		goto n
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
c:
	m.G0 = b + 2576
	return
a:
	return
b:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto o
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto c
p:
	if n == 0 {
		goto b
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	W = Fn10003(m, b+320)
	a = m.M
	if W != 0 {
		goto l
	}
	goto b
j:
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	Fn9872(m, b+2560, b+336)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	n = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = J
	if 1 < uint64(n+-1) {
		goto p
	}
	q = J
	goto k
o:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto c
f:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w < 1 {
		goto q
	}
	bf = *(*float64)(unsafe.Add(a, uint32(l5)))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	x = w
	g = 0
	k = e
r:
	if uint32(x) <= uint32(g) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ac) <= uint32(g) {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(k+ad)))
	if d == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(d) {
		goto s
	}
	p = 1
	r = base.F64_reinterpret_i64(d)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = r
	if aB != 72 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bf))+12))
	if af == 0 {
		goto u
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	Fn10157(m, b+416, b+128, 111680, 2944536)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l5)))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	Fn9870(m, b+432, b+112, b+96, b+80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
v:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aV
w:
	A = g + 1
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if A < B {
		x = B
		g = A
		k = k + 8
		goto r
	}
q:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto x
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
m:
	if F == 0 {
		goto g
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	aa = Fn10003(m, b+224)
	a = m.M
	if aa == 0 {
		goto g
	}
	goto f
d:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = L
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	aD = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	Fn9424(m, b+2560, b+208, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	p = aE
	r = bh
	goto h
s:
	if d&4398046511104 == 0 {
		goto y
	}
	y = b + 2560
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	o = aC
	P = bg
z:
	if base.I32_wrap_i64(o) != 0 {
		p = o
		r = P
		goto h
	}
	goto d
y:
	o = int64(uint64(d)>>43) & 255
	P = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto z
t:
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	Fn10157(m, b+400, b+192, 111680, 6195120)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	Fn9870(m, b+448, b+176, b+160, b+144)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto w
u:
	h = Fn10049(m, ab, 72)
	a = m.M
	i = e + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	z = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	Fn10109(m, h, z, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(h)
	aP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	Fn9301(m, b+2560, b+48, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aT
	goto v
x:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	goto c
n:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto c
}
func Fn790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var U, b, V, W, X, Y, p, e, q, Z, f, h, aa, c, r, ab int32
	var ac, ad, ae, af, i, s, t, l, ag, ah, ai, u, aj, v, n, ak int32
	var al, am, an, ao, j, w, ap, g, aq, k, o, ar, x, y, z, A int32
	var as, at, au, av, aw int32
	var d, B, ax, ay, az, aA, C, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var D, aK, aL, aM, aN, E, aO, aP, aQ, aR, aS, aT, aU, F, G, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, H, I, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, J, bo int64
	var bp, bq, br int64
	var K, L, N, bs, O, P, bt, Q, R, S, T, bu, bv float64
	U = m.G0
	b = U - 2592
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(V-(b+528)) < 131073 {
		goto f
	}
	Fn8678(m, b+528)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(B+-1) {
		goto m
	}
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 885240)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	Fn8752(m, b+512, b+368)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	q = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+q))) = p
	N = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = N
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	aB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	Fn9212(m, b+2576, b+352, b+336)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	f = b + 448
	h = b + 320
	aa = m.G0
	c = aa - 48
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if r == 6 {
		goto n
	}
	if r != 33 {
		goto o
	}
	aG = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH
	Fn8721(m, c+32, c+16)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aJ
	Fn8779(m, f, c)
	a = m.M
i:
	m.G0 = c + 48
	D = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(D+-1) {
		goto p
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+448))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if B == 0 {
		goto h
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ay
	X = Fn10003(m, b+384)
	a = m.M
	if X == 0 {
		goto h
	}
	goto g
n:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = *(*float64)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+base.I32_trunc_sat_f64_u(bs))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[14]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(ad)>>4) & 1)
	goto i
o:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto i
j:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = N
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	Fn9894(m, b+496, b+288, b+272, b+256, b+240)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	i = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if i < 6 {
		goto b
	}
	if i&2147483519 == 67 {
		goto b
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+496))
	s = 0
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bt) != s) == s {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Q = *(*float64)(unsafe.Add(a, uint32(l3)))
	R = *(*float64)(unsafe.Add(a, uint32(b)+496))
	G = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if G != 1 {
		goto q
	}
	if F != 1 {
		goto c
	}
	if base.F64_ne(R, Q) != 0 {
		goto c
	}
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ao == 0 {
		goto r
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bm
	j = 0
	w = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+w))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(w)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if ap == j {
		goto s
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+512))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if bn == 7 {
		goto t
	}
	g = 0
u:
	if g == 0 {
		k = j
		goto v
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(e+g)+6)))
	k = aq
v:
	if k == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+k<<2&28)+uint32(_consts[15])))
	if int32(uint32(o)>>16) != k {
		goto l
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+504))
	ar = *(*int32)(unsafe.Add(a, uint32(e+g)+12))
	x = e + ar
	y = o & 65535
	z = 3
	A = y << (uint(z) % 32)
	bv = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(x+A+o&65528)+8)) = bv
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(J)
	if uint32(base.I32_wrap_i64(J)) < uint32(z) {
		goto e
	}
	Fn10056(m, g)
	a = m.M
e:
	m.G0 = b + 2592
	return
p:
	if D == 0 {
		goto k
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aL
	ae = Fn10003(m, b+304)
	a = m.M
	if ae == 0 {
		goto k
	}
	goto j
c:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	Fn10157(m, b+480, b+160, 376, 6030744)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = i + -6
	if 27 < uint32(u) {
		goto d
	}
	if int32(1)<<(uint(u)%32)&134217731 == 0 {
		goto d
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	Fn8763(m, b+416, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+416))
	H = *(*int64)(unsafe.Add(a, uint32(b)+488))
	T = *(*float64)(unsafe.Add(a, uint32(b)+480))
	I = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if I != 1 {
		goto w
	}
	if H != 1 {
		goto b
	}
	if base.F64_eq(S, T) != 0 {
		goto d
	}
	goto b
q:
	t = base.I32_wrap_i64(F)
	l = base.I32_wrap_i64(G)
	if l&-129 != 67 {
		goto x
	}
	if t&-129 == 67 {
		goto y
	}
x:
	if l != t {
		goto c
	}
	if l != 4 {
		goto z
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	ag = Fn10146(m, b+224, b+208)
	a = m.M
	if ag != 0 {
		goto c
	}
	goto b
y:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a2
	ah = Fn10130(m, b+192, b+176)
	a = m.M
	if ah != 0 {
		goto b
	}
	goto c
z:
	if base.I32_trunc_sat_f64_u(R) != base.I32_trunc_sat_f64_u(Q) {
		goto c
	}
	goto b
d:
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	Fn8763(m, b+400, b+64)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	Fn9299(m, b+2576, b+48, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
w:
	v = base.I32_wrap_i64(H)
	n = base.I32_wrap_i64(I)
	if n&-129 != 67 {
		goto A
	}
	if v&-129 == 67 {
		goto B
	}
A:
	if n != v {
		goto b
	}
	if n != 4 {
		goto C
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ba
	ak = Fn10146(m, b+128, b+112)
	a = m.M
	if ak == 0 {
		goto d
	}
	goto b
B:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	al = Fn10130(m, b+96, b+80)
	a = m.M
	if al == 0 {
		goto b
	}
	goto d
C:
	if base.I32_trunc_sat_f64_u(S) == base.I32_trunc_sat_f64_u(T) {
		goto d
	}
	goto b
s:
	Fn10017(m, 42, 96824)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 43, 262008)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	g = base.I32_trunc_sat_f64_u(bu)
	goto u
l:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	Fn9166(m, b+2576, b+16, 677776, b, 6030816, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1118(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, k, H, I, J, K, L, N, O, P, o, Q, R, S, T int64
	var U, V, W, p, q, X, Y, Z, aa, r, ab, ac, s, ad, t, u int64
	var ae, af, ag, ah, ai, aj, ak, al, am, h, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, v, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var w int64
	var aI, b, x, l, aJ, aK, aL, aM, i, aN, aO, y, aP, z, aQ, aR int32
	var aS, j, n, d, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, A int32
	var e, B, a4, a5, g, a6, C, a7, D, E, a8, a9 int32
	var ba, F, G, bb, bc, bd, be, bf float64
	_ = aO
	c = 0
	aI = m.G0
	b = aI - 544
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if x != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= aJ {
		goto g
	}
	k = -2251799813685248
h:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
i:
	O = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = P
	j = l
c:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	d = n + j
	ba = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ba
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	Q = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Q
	Fn10157(m, b+496, b+320, 6328, 4483824)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if aU != 9 {
		goto j
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	Fn9603(m, b+480, b+240, b+224)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
k:
	r = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(r+-1) {
		goto l
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto d
	}
b:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 544
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if aQ != 0 {
		goto m
	}
	aR = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = aR
	j = z
	goto c
n:
	y = b + 384
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	J = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aP != 1 {
		j = l
		goto c
	}
	z = l
	goto e
f:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = I
	if x != 1 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	z = aL
	goto e
g:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	f = *(*int64)(unsafe.Add(a, uint32(l1+aK)+168))
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
		goto i
	}
	if f&4398046511104 != 0 {
		goto n
	}
	k = f
	goto h
o:
	aM = m.G0
	i = aM - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(i))) = 33554836
	aN = *(*int32)(unsafe.Add(a, _consts[16]))
	aO = Fn9991(m, aN, 33554854, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	L = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	Fn10015(m, b+336)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	V = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	Fn10157(m, b+448, b+304, 45176, 6255024)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	X = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	Fn9870(m, b+480, b+288, b+272, b+256)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto k
d:
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	bb = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	ad = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	Fn10157(m, b+432, b+192, 315416, 4483896)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	Fn9870(m, b+464, b+176, b+160, b+144)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ai
	bc = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bc
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	Fn10157(m, b+416, b+128, 45288, 4483968)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	Fn9933(m, b+384, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	bd = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Fn10157(m, b+384, b+32, 3152, 4484040)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+392))
	A = 2
	Fn9120(m, b+400, A)
	a = m.M
	bf = *(*float64)(unsafe.Add(a, uint32(b)+400))
	e = n + base.I32_trunc_sat_f64_u(bf)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = be
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bd
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18])))
	if B != 0 {
		goto p
	}
	a4 = Fn10115(m, 553496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(a4)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	Fn9394(m, b+384, b+16, 2333760, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
q:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = aD
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	aE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = aF
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = j
	g = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if g == 0 {
		goto b
	}
	a6 = 0
	C = *(*int32)(unsafe.Add(a, _consts[19]))
	if C == a6 {
		goto b
	}
	if uint32(g) < uint32(C) {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[20]))
	D = int32(uint32(g) >> 5)
	E = a7 + D&134217472 + D&224
	aG = *(*int64)(unsafe.Add(a, uint32(E)))
	aH = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if aG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(aH^-1) == 0 {
		goto b
	}
r:
	a8 = *(*int32)(unsafe.Add(a, _consts[21]))
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(g)>>9)))) = uint8(a9)
	goto b
l:
	if r == 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	aY = Fn10003(m, b+208)
	a = m.M
	if aY == 0 {
		goto b
	}
	goto d
p:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(B)
	goto q
}
func Fn1194(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, j, c, d, C, e, h, D, k, l, n, E, F int32
	var o, f, G, g, i, H, p, q, r, I, J int32
	var K, L, s, N, O float64
	var P, Q, R, S, t, u, T, U, v, w, V, W, X, Y, x, y int64
	var Z, aa int64
	z = m.G0
	b = z - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if P == 7 {
		goto g
	}
	d = j
h:
	if d == 0 {
		e = j
		goto i
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = C
i:
	if e == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[22])))
	if int32(uint32(h)>>16) != e {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + D
	l = h & 65535
	n = l << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	L = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = L
j:
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn9881(m, b+96, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+96))
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if v != 1 {
		goto k
	}
	if base.F64_ne(s, float64(47)) != 0 {
		goto b
	}
l:
	o = 0
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if V == 7 {
		goto m
	}
	f = o
n:
	if f == 0 {
		g = o
		goto o
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = G
o:
	if g == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[23])))
	if int32(uint32(i)>>16) != g {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + H
	q = i & 65535
	r = q << 3
	W = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	O = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = O
f:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn9881(m, l0, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
p:
	m.G0 = b + 2192
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(K)
	goto h
d:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	Fn9162(m, b+112, b+80, 278456, 3554592)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto j
b:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto p
k:
	if base.I32_wrap_i64(v) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(s) == 47 {
		goto l
	}
	goto b
m:
	f = base.I32_trunc_sat_f64_u(N)
	goto n
e:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Fn9162(m, b+112, b+32, 305624, 3554664)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var P, b, Q, R, S, T, U, d, h, c, V, W, X, i, Y, Z int32
	var aa, j, ab, ac, ad, k, ae, af, ag, ah, l, ai, aj, ak, n, al int32
	var am, an, o, ao, ap, p, aq, ar, as int32
	var e, q, at, au, r, s, av, aw, ax, ay, t, az, aA, u, v, aB int64
	var aC, w, x, aD, aE, y, z, aF, aG, A, B, aH, aI, C, D, aJ int64
	var aK, E, F, aL, aM, G, H, I, aN, aO, J, K, aP, f, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var L, N, a4, a5, g, O, a6 float64
	P = m.G0
	b = P - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+656)) < 131073 {
		goto f
	}
	Fn8678(m, b+656)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(q+-1) {
		goto g
	}
	L = *(*float64)(unsafe.Add(a, uint32(l4)))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) != 1 {
		goto e
	}
h:
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	Fn10157(m, b+640, b+400, 97528, 2688288)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if d|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	c = h + base.I32_trunc_sat_f64_u(a4)
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	switch V + -12 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 10:
		goto m
	case 12:
		goto n
	}
a:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap == 0 {
		goto o
	}
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 2704
	return
d:
	return
e:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto p
	}
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
g:
	if q == 0 {
		goto e
	}
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	S = Fn10003(m, b+416)
	a = m.M
	if S != 0 {
		goto h
	}
	goto e
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
b:
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(J == 0) == 0 {
		goto q
	}
	g = float64(1)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = g
	O = float64(0)
	if base.F64_gt(g, O)|base.F64_lt(g, O) != 0 {
		goto s
	}
	p = h + l1
	a6 = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a6
	K = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	aP = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	Fn10157(m, b+608, b+160, 6328, 2688360)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	Fn9876(m, b+448, b+144, b+128, b+112, b+96)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aX
s:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as == 0 {
		goto t
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto c
n:
	if d != 195 {
		goto u
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = am
v:
	if o != 79 {
		goto a
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = F
	aL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	G = 4681829362721357824
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	ao = Fn10130(m, b+384, b+368)
	a = m.M
	if ao != 0 {
		goto b
	}
	goto a
l:
	if d != 195 {
		goto w
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = aj
x:
	if n != 79 {
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aK
	E = 4681855751000424448
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	al = Fn10130(m, b+352, b+336)
	a = m.M
	if al == 0 {
		goto a
	}
	goto b
k:
	if d != 195 {
		goto y
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = ag
z:
	if l != 79 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	aH = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	C = 4681802974442291200
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	ai = Fn10130(m, b+320, b+304)
	a = m.M
	if ai != 0 {
		goto b
	}
	goto a
m:
	if d != 195 {
		goto A
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = ac
B:
	if k != 79 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	aD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aE
	y = 4681842556860891136
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	ae = Fn10130(m, b+288, b+272)
	a = m.M
	if ae != 0 {
		goto b
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	aF = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	A = 4681844755884146688
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	af = Fn10130(m, b+256, b+240)
	a = m.M
	if af != 0 {
		goto b
	}
	goto a
j:
	if d != 195 {
		goto C
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = Z
D:
	if j != 79 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	aB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aC
	w = 4682032222616682496
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	ab = Fn10130(m, b+224, b+208)
	a = m.M
	if ab != 0 {
		goto b
	}
	goto a
i:
	if d != 195 {
		goto E
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = W
F:
	if i != 79 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = t
	az = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	u = 4681506106302791680
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	Y = Fn10130(m, b+192, b+176)
	a = m.M
	if Y != 0 {
		goto b
	}
	goto a
E:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = X
	goto F
C:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = aa
	goto D
A:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = ad
	goto B
y:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = ah
	goto z
w:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = ak
	goto x
u:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = an
	goto v
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
q:
	a5 = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(J == 7) & base.B2i32(base.I32_trunc_sat_f64_u(a5) == 0))
	goto r
t:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	goto c
}
func Fn2057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var G, a, H, I, J, K, L, N, O, P, Q, R, S, T, i, p int32
	var U, V, W, X, Y, q, d, Z, r, aa, ab, ac int32
	var c, s, t, ad, ae, af, ag, ah, ai, aj, ak, u, al, am, an, ao int64
	var v, w, ap, aq, f, g, ar, as, at, x, e, au, av, aw, ax, ay int64
	var az, aA, y, aB, aC, aD, aE, aF, aG, aH, aI, z, A, B, aJ, aK int64
	var aL, aM, aN, h, j, C, aO, aP, aQ, aR, aS, aT, aU, aV, aW, D int64
	var E, F, k, l, aX, aY, n, o, aZ float64
	G = m.G0
	a = G - 2784
	m.G0 = a
	if 33030144 <= uint32(a+736) {
		goto b
	}
	H = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(H-(a+736)) < 131073 {
		goto b
	}
	Fn8678(m, a+736)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = s
	t = 4683474781872324608
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = t
	ad = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = t
	Fn9900(m, a+720, a+400, a+384)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ag
	Fn10157(m, a+704, a+368, 105456, 4539336)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ak
	Fn9881(m, a+544, a+352, a+336)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+552))
	if 1 < uint64(u+-1) {
		goto g
	}
	E = *(*float64)(unsafe.Add(b, uint32(a)+544))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto c
	}
d:
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	p = i + l1
	y = int64(*(*uint8)(unsafe.Add(b, uint32(p)+1120)))
	aX = *(*float64)(unsafe.Add(b, uint32(p)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = y
	aB = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aB
	Fn10157(m, a+640, a+144, 592584, 4541424)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aD
	Fn10157(m, a+624, a+128, 97528, 4541496)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+632))
	if aE&4294967167 != 67 {
		goto h
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aG
i:
	z = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = 4693339394038300672
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = 0
	Fn10143(m, a+528, 3, a+432)
	b = m.M
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+536))
	aY = *(*float64)(unsafe.Add(b, uint32(a)+528))
	Fn10157(m, a+592, a+96, 214592, 4541568)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aN
	Fn10157(m, a+528, a+80, 128032, 4541640)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+536))
	if h == 0 {
		goto j
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+528))
	if h != 7 {
		j = h
		o = n
		goto e
	}
	if base.I32_trunc_sat_f64_u(n) != 0 {
		j = h
		o = n
		goto e
	}
j:
	j = 7
	o = float64(0)
e:
	q = 3
	Fn9120(m, a+576, q)
	b = m.M
	aZ = *(*float64)(unsafe.Add(b, uint32(a)+576))
	d = i + base.I32_trunc_sat_f64_u(aZ)
	*(*uint8)(unsafe.Add(b, uint32(d)+17)) = uint8(aL)
	Z = 195
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(Z)
	*(*uint8)(unsafe.Add(b, uint32(d)+18)) = uint8(j)
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = 4693338775563010048
	*(*float64)(unsafe.Add(b, uint32(d)+32)) = aY
	*(*float64)(unsafe.Add(b, uint32(d)+40)) = o
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(q)
	r = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[24])))
	if r != 0 {
		goto k
	}
	aa = Fn10115(m, 592840)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = base.F64_convert_i32_u(aa)
	C = 72
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = C
	aO = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aQ
	Fn9394(m, a+528, a+64, 2346648, a+48)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
l:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a))) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aW
	Fn9870(m, a+528, a+32, a+16, a)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
m:
	D = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(b, uint32(l0))) = D
	m.G0 = a + 2784
	return
a:
	return
c:
	an = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ao
	Fn10157(m, a+688, a+304, 592104, 4539408)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = v
	w = 1
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = w
	ap = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aq
	Fn9940(m, a+528, a+288, a+272)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+536))
	if f == 0 {
		goto n
	}
	k = *(*float64)(unsafe.Add(b, uint32(a)+528))
	if f != 7 {
		g = f
		l = k
		goto f
	}
	if base.I32_trunc_sat_f64_u(k) != 0 {
		g = f
		l = k
		goto f
	}
n:
	g = 7
	l = float64(0)
f:
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = g
	ar = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = as
	at = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = at
	Fn10157(m, a+672, a+256, 592120, 4541352)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, _consts[25]))
	S = Fn10113(m, R+7701, l1)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = base.F64_convert_i32_u(S)
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = x
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	au = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aA
	Fn4515(m, a+528, a+240, l1, a+224, a+208, a+192, a+176, a+160)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto m
g:
	if u == 0 {
		goto d
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = am
	N = Fn10003(m, a+320)
	b = m.M
	if N == 0 {
		goto d
	}
	goto c
h:
	aH = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aI
	Fn9072(m, a+528, a+112)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto i
k:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(r)
	goto l
}
func Fn2764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, T, U, V, c, l, n, e, W, f, o, X, r, s, t int32
	var Y, Z, u, g, aa, h, p, ab, v, w, x, ac, ad, ae, af, ag int32
	var ah, ai, aj, y, i, ak, j, q, al, z, A, B, am, an, ao, C int32
	var ap, k, aq, D, ar, as, at int32
	var d, E, au, av, aw, ax, F, G, ay, az, aA, aB, aC, aD, aE, aF int64
	var H, I, J, K, L, aG, aH, aI, aJ, aK, aL, aM, N, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, O, aX, aY, P, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, Q, R, bi, bj, bk, bl, bm float64
	S = m.G0
	b = S - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+464)) < 131073 {
		goto c
	}
	Fn8678(m, b+464)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	V = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	l = Fn10114(m, l1, 1)
	a = m.M
	n = c + l
	bc = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = bc
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto h
	}
	Fn10056(m, l)
	a = m.M
h:
	bd = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if au == 7 {
		goto i
	}
	e = 0
j:
	if e == 0 {
		f = V
		goto k
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = W
k:
	if f == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[26])))
	if int32(uint32(o)>>16) != f {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	r = c + X
	s = o & 65535
	t = s << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	be = *(*float64)(unsafe.Add(a, uint32(r+t+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = be
l:
	F = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	Fn10157(m, b+416, b+256, 262944, 3532200)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aB
	u = 0
	bf = *(*float64)(unsafe.Add(a, uint32(l2)))
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aC == 7 {
		goto m
	}
	g = u
n:
	if g == 0 {
		h = u
		goto o
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aa
o:
	if h == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[27])))
	if int32(uint32(p)>>16) != h {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	v = c + ab
	w = p & 65535
	x = w << 3
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	bg = *(*float64)(unsafe.Add(a, uint32(v+x+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bg
p:
	H = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	ad = *(*int32)(unsafe.Add(a, _consts[25]))
	ae = Fn10113(m, ad+2298, l)
	a = m.M
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	K = 4688989107563528192
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	aG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(ae)
	aH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	aK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	Fn9876(m, l0, b+224, b+208, b+192, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ag != 72 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	bh = *(*float64)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bh))))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(ah)
r:
	N = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(N+-1) {
		goto s
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+432))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) != 1 {
		goto b
	}
f:
	m.G0 = b + 2512
	return
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(bd)
	goto j
d:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ax
	Fn9162(m, b+320, b+272, 245536, 3532128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto l
m:
	g = base.I32_trunc_sat_f64_u(bf)
	goto n
e:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aF
	Fn9162(m, b+320, b+240, 305432, 3532272)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto p
q:
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	Fn9872(m, b+432, b+160)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto r
b:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aQ
	y = 0
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aR == 7 {
		goto t
	}
	i = y
u:
	if i == 0 {
		j = y
		goto v
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ak
v:
	if j == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[28])))
	if int32(uint32(q)>>16) != j {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	z = c + al
	A = q & 65535
	B = A << 3
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	bj = *(*float64)(unsafe.Add(a, uint32(z+B+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bj
w:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aW
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(c+an)))
	C = c + ao
	bk = *(*float64)(unsafe.Add(a, uint32(C)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bk
	O = int64(*(*uint8)(unsafe.Add(a, uint32(C)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	aX = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	Fn10157(m, b+352, b+112, 301640, 3532848)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(l3)))
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Fn9120(m, b+336, 2)
	a = m.M
	bm = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = c + base.I32_trunc_sat_f64_u(bm)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(aY)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = bl
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aq)
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	if D != 0 {
		goto x
	}
	ar = Fn10115(m, 307776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(ar)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	Fn9394(m, b+320, b+96, 2223960, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
y:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	ba = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	Fn9933(m, b+320, b+64, b+48, b+32, b+16, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto f
s:
	if N == 0 {
		goto b
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	aj = Fn10003(m, b+144)
	a = m.M
	if aj != 0 {
		goto f
	}
	goto b
t:
	i = base.I32_trunc_sat_f64_u(bi)
	goto u
g:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	Fn9162(m, b+320, b+128, 245448, 3532776)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(D)
	goto y
}
func Fn3078(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, al, b, B, s, f, C, am, an, t, c, h, ao, i, u, ap int32
	var D, E, F, aq, ar, G, j, as, k, v, at, H, I, J, au, l int32
	var av, aw, ax, K, L, ay, az, N, w, x, g, O, aA, aB, P, aC int32
	var Q, aD, R, S, d, e, T, aE, aF, aG, aH, U, V, n, aI, o int32
	var y, aJ, W, X, Y, aK, aL, aM, aN, aO, aP, aQ, Z, aa, z, ab int32
	var ac, aR, A, aS, aT, aU, aV int32
	var p, aW, aX, aY, aZ, ad, ae, a0, a1, a2, a3, a4, a5, af, a6, ag int64
	var ah, a7, a8, a9, ba, q, bb, bc, bd, be, ai, aj, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, ak int64
	var bw, bx, by, bz, bA, bB float64
	_, _, _ = az, aA, aG
	r = 0
	al = m.G0
	b = al - 2464
	m.G0 = b
	B = -1
	s = r
	f = r
	C = r
j:
	if B == 1 {
		d = s
		e = f
		T = C
		goto b
	}
	if 33030144 <= uint32(b+400) {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+400)) < 131073 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = f
	Fn8678(m, b+400)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aW == 7 {
		goto k
	}
	h = t
l:
	if h == 0 {
		i = t
		goto m
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ao
m:
	if i == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[30])))
	if int32(uint32(u)>>16) != i {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	D = c + ap
	E = u & 65535
	F = E << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	bx = *(*float64)(unsafe.Add(a, uint32(D+F+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = bx
n:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	Fn10157(m, b+352, b+144, 263512, 3537312)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	G = 0
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a2 == 7 {
		goto o
	}
	j = G
p:
	if j == 0 {
		k = G
		goto q
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = as
q:
	if k == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[31])))
	if int32(uint32(v)>>16) != k {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	H = c + at
	I = v & 65535
	J = I << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	bz = *(*float64)(unsafe.Add(a, uint32(H+J+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+296)) = bz
r:
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a6
	l = b + 376
	if base.I32_wrap_i64(af) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = l
	Fn10017(m, 42, 96824)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if aV != 2 {
		goto u
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
v:
	m.G0 = b + 2464
	return
a:
	aQ = int32(m.ExcTag)
	bt = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aQ == 0 {
		goto w
	}
	m.ExcPending = 1
x:
	return
b:
	if T != 0 {
		goto y
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = d
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn9881(m, b+248, b+80, b+64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 2
	aF = *(*int32)(unsafe.Add(a, _consts[4]))
	U = aF
z:
	V = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = U + -1
	bA = *(*float64)(unsafe.Add(a, uint32(l1)))
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bf == 7 {
		goto A
	}
	n = V
B:
	if n == 0 {
		o = V
		goto C
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = aI
C:
	if o == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[32])))
	if int32(uint32(y)>>16) != o {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	W = d + aJ
	X = y & 65535
	Y = X << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	bB = *(*float64)(unsafe.Add(a, uint32(W+Y+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+200)) = bB
D:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if aL != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = e
	Fn10017(m, 42, 96824)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto f
k:
	h = base.I32_trunc_sat_f64_u(bw)
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = f
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	Fn9162(m, b+312, b+160, 245536, 3537240)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto n
o:
	j = base.I32_trunc_sat_f64_u(by)
	goto p
e:
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = f
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	Fn9162(m, b+296, b+128, 245536, 3537384)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto r
s:
	ag = 2
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	ah = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn9166(m, b+280, b+112, 263512, b+96, 3537456, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = 0
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	L = K + 1
	*(*int32)(unsafe.Add(a, _consts[4])) = L
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	if K < ay {
		Q = L
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = l
	az = 0
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	if N <= w {
		O = w
		goto F
	}
	x = w
G:
	if x != 0 {
		goto H
	}
	g = 8
I:
	if g < N {
		x = g
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = g
	O = g
F:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[7]))
	P = Fn8674(m, aB, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[7])) = P
	if P != 0 {
		goto J
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = *(*int32)(unsafe.Add(a, _consts[7]))
	R = aD + Q*164 + -164
	S = b + 180
	if S == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	d = c
	e = l
	T = 0
	goto b
J:
	aC = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = aC
	goto h
H:
	g = x << 1
	goto I
K:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 1
	U = aH
	goto z
A:
	n = base.I32_trunc_sat_f64_u(bA)
	goto B
g:
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = e
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	Fn9162(m, b+200, b+48, 245536, 3537528)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = d
	bl = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	Fn9166(m, b+184, b+32, 263512, b+16, 3537600, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bq
	aO = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if aO != 1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = e
	br = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	Fn10015(m, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto f
w:
	Z = int32(bt)
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	z = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = b + 180
	ac = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ac == 0 {
		goto i
	}
	if ab == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if aR == ab {
		goto L
	}
	A = 0
M:
	if A != 0 {
		aS = *(*int32)(unsafe.Add(a, uint32(b)+2460))
		aT = *(*int32)(unsafe.Add(a, uint32(b)+2456))
		B = A
		s = aS
		f = aT
		C = aa
		goto j
	}
	Fn66(m, z, aa)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	A = ac
	goto M
u:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto v
}
func Fn3446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, P, Q, e, h, R, S, T, U, k, l, q, n, o int32
	var r, d, s, V, W, t, X, Y, Z, aa, u, ab, ac, ad, i, ae int32
	var j, p, af, v, w, x, ag, ah, ai, aj int32
	var c, y, z, ak, al, am, an, ao, ap, aq, ar, as, at, A, B, C int64
	var au, av, aw, ax, ay, f, az, aA, aB, aC, g, D, E, aD, aE, aF int64
	var aG, aH, F, G, H, aI, I, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, J, a9, ba, K, L, bb float64
	N = m.G0
	b = N - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+544)) < 131073 {
		goto h
	}
	Fn8678(m, b+544)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	Q = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	h = e + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h)+256)))
	a7 = *(*float64)(unsafe.Add(a, uint32(h)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[33]))))
	a8 = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	ak = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	an = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	Fn9876(m, b+464, b+320, b+304, b+288, b+272)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	Fn9900(m, b+528, b+256, b+240)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	Fn10157(m, b+368, b+224, 871496, 5913960)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	J = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = J
	C = B & 4294967295
	if C == 72 {
		k = 0
		goto k
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	Fn9115(m, b+496, b+208)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	Fn10116(m, b+192)
	a = m.M
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	k = base.I32_trunc_sat_f64_u(a9)
k:
	l = e + k
	q = base.I32_trunc_sat_f64_u(J)
	n = e + q
	ba = *(*float64)(unsafe.Add(a, uint32(l2)))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ay == 7 {
		goto l
	}
	o = 0
m:
	r = e + o
	d = Q
n:
	if C != 72 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if s <= d {
		goto b
	}
	if uint32(s) <= uint32(d) {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(V) <= uint32(d) {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = *(*int64)(unsafe.Add(a, uint32(e+W+d<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	aI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aI
	if base.I32_wrap_i64(H) != 0 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(q)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	Fn9424(m, b+448, b+128, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
q:
	i = d + 1
e:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aN
	if o != 0 {
		goto r
	}
	j = 0
s:
	if j == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(e+5914032+j<<2&28)))
	if int32(uint32(p)>>16) != j {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)+12))
	v = e + af
	w = p & 65535
	x = w << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aO
	bb = *(*float64)(unsafe.Add(a, uint32(v+x+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bb
j:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	Fn10157(m, b+416, b+96, 871544, 5914104)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	Fn10157(m, b+400, b+80, 871560, 5914176)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a2
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	Fn9933(m, b+368, b+64, b+48, b+32, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		d = i
		goto n
	}
a:
	return
l:
	o = base.I32_trunc_sat_f64_u(ba)
	goto m
c:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = G
	goto d
b:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if aF != 0 {
		goto t
	}
	if k == 0 {
		goto u
	}
t:
	Fn10117(m)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	Fn9116(m, b+368, b+144)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
u:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 2592
	return
o:
	az = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	Fn9207(m, b+368, b+176)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aC
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(Y) < 3 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(Z) <= 2 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+aa)+16))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
g:
	E = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(E+-1) {
		goto w
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+336))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		i = d
		goto e
	}
	goto b
p:
	if f&4398046511104 != 0 {
		t = b + 368
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
f:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	goto g
v:
	if g&4398046511104 != 0 {
		u = b + 336
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
w:
	if E == 0 {
		i = d
		goto e
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	ab = Fn10003(m, b+160)
	a = m.M
	if ab == 0 {
		i = d
		goto e
	}
	goto b
r:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	j = ae
	goto s
i:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	Fn9162(m, b+368, b+112, 871608, 5914032)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn3523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, J, n, K, L, N, O, o, e int32
	var d, P, Q, p, R, S, T, U, V, W, f, g, q, X, Y, Z int32
	var aa, ab int32
	var c, r, s, t, ac, ad, ae, af, ag, u, ah, ai, aj, ak, i, al int64
	var am, an, ao, ap, aq, ar, v, w, x, as, at, au, av, aw, h, j int64
	var y, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, z, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var A, B, aZ, a0, k, l, a1 float64
	C = m.G0
	b = C - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+720)) < 131073 {
		goto d
	}
	Fn8678(m, b+720)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	c = 0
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
	F = *(*int32)(unsafe.Add(a, _consts[25]))
	G = Fn10113(m, F+7504, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(G)
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	s = 2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	t = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	ac = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	Fn3157(m, b+576, b+416, l1, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(u+-1) {
		goto g
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+576))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto c
	}
b:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	Fn3501(m, l0, l1, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		m.G0 = b + 2768
		return
	}
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ak
	Fn10157(m, b+688, b+304, 262976, 4607160)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if i == 0 {
		goto e
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+688))
	n = base.I32_trunc_sat_f64_u(aZ)
	if i != 7 {
		goto h
	}
	if n == 0 {
		goto e
	}
h:
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	Fn10157(m, b+672, b+288, 97528, 4607232)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if an&4294967167 != 67 {
		goto i
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ap
j:
	v = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4693508031634210816
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4693508650109501440
	Fn10143(m, b+512, 3, b+464)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(b)+520))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = au
	Fn10157(m, b+640, b+256, 214592, 4607304)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	Fn10157(m, b+512, b+240, 128032, 4607376)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if h == 0 {
		goto k
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if h != 7 {
		j = h
		l = k
		goto f
	}
	if base.I32_trunc_sat_f64_u(k) != 0 {
		j = h
		l = k
		goto f
	}
k:
	j = 7
	l = float64(0)
f:
	o = 4
	Fn9120(m, b+624, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	d = e + base.I32_trunc_sat_f64_u(a1)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(as)
	P = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(P)
	Q = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4693368118779576320
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a0
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	if p != 0 {
		goto l
	}
	R = Fn10115(m, 612544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(R)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	ax = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	Fn9394(m, b+512, b+224, 2368824, b+208)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
m:
	if base.I32_wrap_i64(i) != 72 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(e+n)+12))
	if T == 0 {
		goto o
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	Fn10157(m, b+608, b+128, 111680, 4607448)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	Fn9870(m, b+512, b+112, b+96, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
g:
	if u == 0 {
		goto c
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	I = Fn10003(m, b+320)
	a = m.M
	if I != 0 {
		goto b
	}
	goto c
i:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	Fn9072(m, b+512, b+272)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
l:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(p)
	goto m
n:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	Fn10157(m, b+592, b+192, 111680, 6265104)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	Fn9870(m, b+512, b+176, b+160, b+144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
o:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	f = Fn10049(m, W, 72)
	a = m.M
	g = e + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	q = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	aI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	Fn10109(m, f, q, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(f)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	aK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	Fn9301(m, b+512, b+48, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4030(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, k, H, I, J, K, L, N, O, P, o, Q, R, S, T int64
	var U, V, W, p, q, X, Y, Z, aa, r, ab, ac, s, ad, t, u int64
	var ae, af, ag, ah, ai, aj, ak, al, am, h, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, v, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var w int64
	var aI, b, x, l, aJ, aK, aL, aM, i, aN, aO, y, aP, z, aQ, aR int32
	var aS, j, n, d, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, A int32
	var e, B, a4, a5, g, a6, C, a7, D, E, a8, a9 int32
	var ba, F, G, bb, bc, bd, be, bf float64
	_ = aO
	c = 0
	aI = m.G0
	b = aI - 544
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if x != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= aJ {
		goto g
	}
	k = -2251799813685248
h:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
i:
	O = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = P
	j = l
c:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	d = n + j
	ba = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ba
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	Q = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Q
	Fn10157(m, b+496, b+320, 6328, 3656328)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if aU != 9 {
		goto j
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	Fn9603(m, b+480, b+240, b+224)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
k:
	r = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(r+-1) {
		goto l
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto d
	}
b:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 544
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if aQ != 0 {
		goto m
	}
	aR = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = aR
	j = z
	goto c
n:
	y = b + 384
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	J = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aP != 1 {
		j = l
		goto c
	}
	z = l
	goto e
f:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = I
	if x != 1 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	z = aL
	goto e
g:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	f = *(*int64)(unsafe.Add(a, uint32(l1+aK)+168))
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
		goto i
	}
	if f&4398046511104 != 0 {
		goto n
	}
	k = f
	goto h
o:
	aM = m.G0
	i = aM - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(i))) = 33554836
	aN = *(*int32)(unsafe.Add(a, _consts[16]))
	aO = Fn9991(m, aN, 33554854, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	L = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	Fn10015(m, b+336)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	V = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	Fn10157(m, b+448, b+304, 45176, 6210384)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	X = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	Fn9870(m, b+480, b+288, b+272, b+256)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto k
d:
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	bb = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	ad = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	Fn10157(m, b+432, b+192, 315416, 3656400)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	Fn9870(m, b+464, b+176, b+160, b+144)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ai
	bc = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bc
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	Fn10157(m, b+416, b+128, 45288, 3656472)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	Fn9933(m, b+384, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	bd = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Fn10157(m, b+384, b+32, 3152, 3656544)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+392))
	A = 2
	Fn9120(m, b+400, A)
	a = m.M
	bf = *(*float64)(unsafe.Add(a, uint32(b)+400))
	e = n + base.I32_trunc_sat_f64_u(bf)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = be
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bd
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36])))
	if B != 0 {
		goto p
	}
	a4 = Fn10115(m, 315960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(a4)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	Fn9394(m, b+384, b+16, 2226696, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
q:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = aD
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	aE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = aF
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = j
	g = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if g == 0 {
		goto b
	}
	a6 = 0
	C = *(*int32)(unsafe.Add(a, _consts[19]))
	if C == a6 {
		goto b
	}
	if uint32(g) < uint32(C) {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[20]))
	D = int32(uint32(g) >> 5)
	E = a7 + D&134217472 + D&224
	aG = *(*int64)(unsafe.Add(a, uint32(E)))
	aH = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if aG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(aH^-1) == 0 {
		goto b
	}
r:
	a8 = *(*int32)(unsafe.Add(a, _consts[21]))
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(g)>>9)))) = uint8(a9)
	goto b
l:
	if r == 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	aY = Fn10003(m, b+208)
	a = m.M
	if aY == 0 {
		goto b
	}
	goto d
p:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(B)
	goto q
}
func Fn4345(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var P, a, Q, R, d, S, c, T, U, V, W, e, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as int32
	var f, at float64
	var g, au, h, i, av, aw, ax, ay, j, k, l, az, aA, aB, n, o int64
	var p, aC, aD, aE, q, r, s, aF, aG, aH, t, u, v, aI, aJ, aK int64
	var w, x, y, aL, aM, aN, z, A, B, aO, aP, aQ, C, D, E, aR int64
	var aS, aT, F, G, H, aU, aV, aW, I, J, K, aX, aY, aZ, L, N int64
	var O, a0, a1, a2, a3 int64
	P = m.G0
	a = P - 2976
	m.G0 = a
	if 33030144 <= uint32(a+928) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(Q-(a+928)) < 131073 {
		goto b
	}
	Fn8678(m, a+928)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	d = Fn10114(m, l1, 1)
	b = m.M
	S = 0
	c = *(*int32)(unsafe.Add(b, _consts[25]))
	T = Fn10113(m, c+5255, S)
	b = m.M
	f = base.F64_convert_i32_u(T)
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = f
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = g
	au = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = au
	Fn10157(m, a+896, a+528, 376, 5466264)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	W = *(*int32)(unsafe.Add(b, _consts[1]))
	e = d + W
	X = 6
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(X)
	*(*float64)(unsafe.Add(b, uint32(e)+8)) = f
	Fn10056(m, d)
	b = m.M
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = h
	i = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = h
	av = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ay
	Fn9136(m, a+864, a+512, a+496, a+480, V)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn10113(m, c+5256, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(Z)
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = j
	k = 4691732389074829312
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = k
	l = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = l
	az = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aB
	Fn9430(m, a+864, a+464, a+448, a+432)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn10113(m, c+5257, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = base.F64_convert_i32_u(ab)
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = n
	o = 4693335270869696512
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = o
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = p
	aC = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aE
	Fn9216(m, a+864, a+416, a+400, a+384)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn10113(m, c+5258, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(ad)
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = q
	r = 4693335408308649984
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = s
	aF = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aH
	Fn9216(m, a+864, a+368, a+352, a+336)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn10113(m, c+5259, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = base.F64_convert_i32_u(af)
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = t
	u = 4694394856481488896
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = u
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = v
	aI = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aK
	Fn9216(m, a+864, a+320, a+304, a+288)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn10113(m, c+5260, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = base.F64_convert_i32_u(ah)
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = w
	x = 4693335545747603456
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	aL = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aN
	Fn9216(m, a+864, a+272, a+256, a+240)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn10113(m, c+5261, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = base.F64_convert_i32_u(aj)
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = z
	A = 4693344822876962816
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = B
	aO = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aQ
	Fn9216(m, a+864, a+224, a+208, a+192)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn10113(m, c+5262, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = base.F64_convert_i32_u(al)
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = C
	D = 4693345303913299968
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = E
	aR = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aT
	Fn9430(m, a+864, a+176, a+160, a+144)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn10113(m, c+5263, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(an)
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = F
	G = 4694436088167530496
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	aU = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aW
	Fn9430(m, a+864, a+128, a+112, a+96)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn10113(m, c+5265, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = base.F64_convert_i32_u(ap)
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = I
	J = 4694436294325960704
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = K
	aX = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aZ
	Fn9430(m, a+864, a+80, a+64, a+48)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn10113(m, c+5266, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = base.F64_convert_i32_u(ar)
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = L
	N = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = O
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a))) = a2
	Fn9430(m, a+864, a+32, a+16, a)
	b = m.M
	as = m.ExcPending
	if as == 0 {
		a3 = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a3
		at = *(*float64)(unsafe.Add(b, uint32(e)+8))
		*(*float64)(unsafe.Add(b, uint32(l0))) = at
		m.G0 = a + 2976
		return
	}
a:
	return
}
func Fn5093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ab, b, ac, ad, ae, j, f, k, af, c, t, ag, ah, ai, aj, ak int32
	var al, am, g, l, an, d, u, ao, ap, aq, ar, v, as, at, au, av int32
	var aw, ax, ay, az int32
	var n, w, aA, aB, aC, aD, aE, x, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var y, z, A, B, aN, p, o, C, D, E, aO, q, F, G, aP, aQ int64
	var H, aR, aS, aT, aU, aV, I, aW, aX, aY, aZ, a0, a1, J, K, a2 int64
	var a3, L, N, O, P, a4, r, Q, R, S, a5, s, T, U, a6, a7 int64
	var a8, a9, V, W, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, X, Y, h, e, bo, bp, Z, aa, i float64
	ab = m.G0
	b = ab - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ac-(b+480)) < 131073 {
		goto f
	}
	Fn8678(m, b+480)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = n
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	j = ae + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(j)+368)))
	bm = *(*float64)(unsafe.Add(a, uint32(j)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	aA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aA
	f = b + 416
	k = b + 336
	af = m.G0
	c = af - 48
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if t == 6 {
		goto q
	}
	if t != 33 {
		goto r
	}
	aB = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aC
	Fn8721(m, c+32, c+16)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aE
	Fn8779(m, f, c)
	a = m.M
g:
	m.G0 = c + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(x+-1) {
		goto s
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+416))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243456)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
q:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = *(*float64)(unsafe.Add(a, uint32(k)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+base.I32_trunc_sat_f64_u(bn))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[14]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(ai)>>4) & 1)
	goto g
r:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto g
h:
	Fn9120(m, b+448, 8)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	Fn10157(m, b+432, b+304, 376, 4239456)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	Fn9306(m, b+400, b+288, b+272)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	z = y + -1
	if 3 < uint64(z) {
		goto b
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto t
	}
	A = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(A) {
		goto u
	}
	B = A
v:
	p = B
j:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p
	e = *(*float64)(unsafe.Add(a, uint32(l6)))
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	C = o + -1
	if 3 < uint64(C) {
		goto c
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto w
	}
	D = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(D) {
		goto x
	}
	E = D
y:
	q = E
k:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	F = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	aP = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	Fn9895(m, l4, b+256, b+240, b+224, 2, b+384)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(j)+368)))
	bo = *(*float64)(unsafe.Add(a, uint32(j)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	aR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aR
	g = b + 368
	l = b + 208
	an = m.G0
	d = an - 48
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if u == 6 {
		goto z
	}
	if u != 33 {
		goto A
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aT
	Fn8721(m, d+32, d+16)
	a = m.M
	aU = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aV
	Fn8779(m, g, d)
	a = m.M
l:
	m.G0 = d + 48
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(I+-1) {
		goto B
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto m
	}
n:
	Fn10017(m, 42, 243456)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if x == 0 {
		goto i
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aG
	aj = Fn10003(m, b+320)
	a = m.M
	if aj == 0 {
		goto i
	}
	goto h
b:
	p = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto j
t:
	if base.F64_ge(h, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
C:
	aN = Fn9997(m, h)
	a = m.M
	p = aN
	goto j
u:
	B = 9221120237041090560
	goto v
c:
	q = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
w:
	if base.F64_ge(e, float64(0)) == 0 {
		goto D
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
D:
	aO = Fn9997(m, e)
	a = m.M
	q = aO
	goto k
x:
	E = 9221120237041090560
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = *(*float64)(unsafe.Add(a, uint32(l)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+base.I32_trunc_sat_f64_u(bp))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[14]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(aq)>>4) & 1)
	goto l
A:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto l
m:
	v = b + 400
	Fn9120(m, v, 8)
	a = m.M
	aY = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a1
	Fn10157(m, v, b+176, 376, 4239528)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = K
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	Fn9306(m, b+400, b+160, b+144)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	N = L + -1
	if 3 < uint64(N) {
		goto d
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto E
	}
	O = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(O) {
		goto F
	}
	P = O
G:
	r = P
o:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	Q = o + -1
	if 3 < uint64(Q) {
		goto e
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto H
	}
	R = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(R) {
		goto I
	}
	S = R
J:
	s = S
p:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	T = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	Fn9895(m, l5, b+128, b+112, b+96, 2, b+352)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	Fn10157(m, b+464, b+80, 468616, 4239600)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	Fn9870(m, b+400, b+64, b+48, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bf
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto K
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	Fn10004(m, l0, b+16, b)
	a = m.M
L:
	m.G0 = b + 2528
	return
B:
	if I == 0 {
		goto n
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	ar = Fn10003(m, b+192)
	a = m.M
	if ar == 0 {
		goto n
	}
	goto m
d:
	r = L<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto o
E:
	if base.F64_ge(i, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	a4 = Fn9997(m, i)
	a = m.M
	r = a4
	goto o
F:
	P = 9221120237041090560
	goto G
e:
	s = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto p
H:
	if base.F64_ge(e, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	a5 = Fn9997(m, e)
	a = m.M
	s = a5
	goto p
I:
	S = 9221120237041090560
	goto J
K:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	goto L
}
func Fn5123(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, al, b, B, s, f, C, am, an, t, c, h, ao, i, u, ap int32
	var D, E, F, aq, ar, G, j, as, k, v, at, H, I, J, au, l int32
	var av, aw, ax, K, L, ay, az, N, w, x, g, O, aA, aB, P, aC int32
	var Q, aD, R, S, d, e, T, aE, aF, aG, aH, U, V, n, aI, o int32
	var y, aJ, W, X, Y, aK, aL, aM, aN, aO, aP, aQ, Z, aa, z, ab int32
	var ac, aR, A, aS, aT, aU, aV int32
	var p, aW, aX, aY, aZ, ad, ae, a0, a1, a2, a3, a4, a5, af, a6, ag int64
	var ah, a7, a8, a9, ba, q, bb, bc, bd, be, ai, aj, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, ak int64
	var bw, bx, by, bz, bA, bB float64
	_, _, _ = az, aA, aG
	r = 0
	al = m.G0
	b = al - 2464
	m.G0 = b
	B = -1
	s = r
	f = r
	C = r
j:
	if B == 1 {
		d = s
		e = f
		T = C
		goto b
	}
	if 33030144 <= uint32(b+400) {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+400)) < 131073 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = f
	Fn8678(m, b+400)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aW == 7 {
		goto k
	}
	h = t
l:
	if h == 0 {
		i = t
		goto m
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ao
m:
	if i == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[37])))
	if int32(uint32(u)>>16) != i {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	D = c + ap
	E = u & 65535
	F = E << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	bx = *(*float64)(unsafe.Add(a, uint32(D+F+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = bx
n:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	Fn10157(m, b+352, b+144, 263552, 3369120)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	G = 0
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a2 == 7 {
		goto o
	}
	j = G
p:
	if j == 0 {
		k = G
		goto q
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = as
q:
	if k == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[38])))
	if int32(uint32(v)>>16) != k {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	H = c + at
	I = v & 65535
	J = I << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	bz = *(*float64)(unsafe.Add(a, uint32(H+J+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+296)) = bz
r:
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a6
	l = b + 376
	if base.I32_wrap_i64(af) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = l
	Fn10017(m, 42, 96824)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if aV != 2 {
		goto u
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
v:
	m.G0 = b + 2464
	return
a:
	aQ = int32(m.ExcTag)
	bt = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aQ == 0 {
		goto w
	}
	m.ExcPending = 1
x:
	return
b:
	if T != 0 {
		goto y
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = d
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn9881(m, b+248, b+80, b+64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 2
	aF = *(*int32)(unsafe.Add(a, _consts[4]))
	U = aF
z:
	V = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = U + -1
	bA = *(*float64)(unsafe.Add(a, uint32(l1)))
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bf == 7 {
		goto A
	}
	n = V
B:
	if n == 0 {
		o = V
		goto C
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = aI
C:
	if o == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[39])))
	if int32(uint32(y)>>16) != o {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	W = d + aJ
	X = y & 65535
	Y = X << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	bB = *(*float64)(unsafe.Add(a, uint32(W+Y+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+200)) = bB
D:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if aL != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = e
	Fn10017(m, 42, 96824)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto f
k:
	h = base.I32_trunc_sat_f64_u(bw)
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = f
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	Fn9162(m, b+312, b+160, 245536, 3369048)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto n
o:
	j = base.I32_trunc_sat_f64_u(by)
	goto p
e:
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = f
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	Fn9162(m, b+296, b+128, 245536, 3369192)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto r
s:
	ag = 2
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	ah = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn9166(m, b+280, b+112, 263552, b+96, 3369264, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = 0
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	L = K + 1
	*(*int32)(unsafe.Add(a, _consts[4])) = L
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	if K < ay {
		Q = L
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = l
	az = 0
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	if N <= w {
		O = w
		goto F
	}
	x = w
G:
	if x != 0 {
		goto H
	}
	g = 8
I:
	if g < N {
		x = g
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = g
	O = g
F:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[7]))
	P = Fn8674(m, aB, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[7])) = P
	if P != 0 {
		goto J
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = *(*int32)(unsafe.Add(a, _consts[7]))
	R = aD + Q*164 + -164
	S = b + 180
	if S == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	d = c
	e = l
	T = 0
	goto b
J:
	aC = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = aC
	goto h
H:
	g = x << 1
	goto I
K:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 1
	U = aH
	goto z
A:
	n = base.I32_trunc_sat_f64_u(bA)
	goto B
g:
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = e
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	Fn9162(m, b+200, b+48, 245536, 3369336)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = d
	bl = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	Fn9166(m, b+184, b+32, 263552, b+16, 3369408, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bq
	aO = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if aO != 1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = e
	br = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	Fn10015(m, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto f
w:
	Z = int32(bt)
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	z = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = b + 180
	ac = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ac == 0 {
		goto i
	}
	if ab == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if aR == ab {
		goto L
	}
	A = 0
M:
	if A != 0 {
		aS = *(*int32)(unsafe.Add(a, uint32(b)+2460))
		aT = *(*int32)(unsafe.Add(a, uint32(b)+2456))
		B = A
		s = aS
		f = aT
		C = aa
		goto j
	}
	Fn66(m, z, aa)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	A = ac
	goto M
u:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto v
}
func Fn5172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, K, L, k, N, O, P, l, Q, R, S, n, T int32
	var U, V, o, W, X, Y, p, Z, aa, ab, q, ac, ad, ae, r, af int32
	var ag, ah, ai, aj int32
	var s, ak, al, t, d, am, an, ao, ap, aq, u, e, ar, as, at, au int64
	var av, v, f, aw, ax, ay, az, aA, w, g, aB, aC, aD, aE, aF, x int64
	var h, aG, aH, aI, aJ, aK, y, i, aL, aM, aN, aO, aP, z, j, aQ int64
	var aR, aS, A, aT, aU, aV, aW, aX, aY, aZ, B, c, a0, C, D, E int64
	var a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, F, G, bc float64
	H = m.G0
	b = H - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+816)) < 131073 {
		goto c
	}
	Fn8678(m, b+816)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = al
	K = Fn10129(m, b+544, 2856, 6)
	a = m.M
	if K == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	k = L + l1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(k)+144)))
	a5 = *(*float64)(unsafe.Add(a, uint32(k)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = a5
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	am = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	Fn9870(m, l0, b+528, b+512, b+496)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = b + 2864
	return
a:
	return
g:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aq
	O = Fn10129(m, b+480, 216, 6)
	a = m.M
	if O == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	l = P + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	a6 = *(*float64)(unsafe.Add(a, uint32(l)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = a6
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	ar = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	Fn9870(m, l0, b+464, b+448, b+432)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
h:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
	R = Fn10129(m, b+416, 96584, 7)
	a = m.M
	if R == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	n = S + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(n)+176)))
	a7 = *(*float64)(unsafe.Add(a, uint32(n)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = a7
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	aw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ay
	Fn9870(m, l0, b+400, b+384, b+368)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
i:
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	U = Fn10129(m, b+352, 134344, 3)
	a = m.M
	if U == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	o = V + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(o)+192)))
	a8 = *(*float64)(unsafe.Add(a, uint32(o)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = a8
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	aB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	Fn9870(m, l0, b+336, b+320, b+304)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
j:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aF
	X = Fn10129(m, b+288, 270336, 5)
	a = m.M
	if X == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	p = Y + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(p)+208)))
	a9 = *(*float64)(unsafe.Add(a, uint32(p)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = a9
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	aG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	Fn9870(m, l0, b+272, b+256, b+240)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
k:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	aa = Fn10129(m, b+224, 270320, 5)
	a = m.M
	if aa == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	q = ab + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(q)+224)))
	ba = *(*float64)(unsafe.Add(a, uint32(q)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ba
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	aL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	Fn9870(m, l0, b+208, b+192, b+176)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
l:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	ad = Fn10129(m, b+160, 123936, 4)
	a = m.M
	if ad == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	r = ae + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(r)+240)))
	bb = *(*float64)(unsafe.Add(a, uint32(r)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bb
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	Fn9870(m, l0, b+144, b+128, b+112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
m:
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(A+-1) {
		goto n
	}
	F = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto d
	}
e:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aV&4294967167 != 67 {
		goto o
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aX
f:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a0
	bc = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 4691550282461478912
	Fn10143(m, b+800, 3, b+624)
	a = m.M
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	E = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a2
	Fn9118(m, b+608, b+64, b+48, b+32, b+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	Fn10015(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
n:
	if A == 0 {
		goto e
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	ag = Fn10003(m, b+96)
	a = m.M
	if ag == 0 {
		goto e
	}
	goto d
o:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	Fn9072(m, b+672, b+80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var S, b, T, U, V, g, W, c, e, o, X, Y, p, Z, q, h int32
	var aa, i, l, ab, r, s, t, ac, ad, u, ae, af, ag, v, ah, ai int32
	var aj, w, ak, al, am, an, ao, ap, d, x, j, aq, k, n, ar, y int32
	var z, A, as, B, at, au int32
	var f, av, aw, C, ax, ay, D, az, aA, E, aB, aC, F, G, aD, aE int64
	var H, I, aF, aG, J, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, K, aV, aW, L, N, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var O, a5, a6, a7, a8, a9, ba, bb, bc, bd, P int64
	var be, bf, bg, Q, R, bh, bi, bj float64
	S = m.G0
	b = S - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+560)) < 131073 {
		goto d
	}
	Fn8678(m, b+560)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aw
	Fn10157(m, b+544, b+368, 97528, 3115248)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if g|128 == 195 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	d = W
a:
	x = 0
	bh = *(*float64)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 7 {
		goto j
	}
	j = x
k:
	if j == 0 {
		k = x
		goto l
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = aq
l:
	if k == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[40])))
	if int32(uint32(n)>>16) != k {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	y = d + ar
	z = n & 65535
	A = z << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	bi = *(*float64)(unsafe.Add(a, uint32(y+A+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bi
f:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a4
	B = d + l1
	bj = *(*float64)(unsafe.Add(a, uint32(B)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bj
	O = int64(*(*uint8)(unsafe.Add(a, uint32(B)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	Fn10157(m, b+480, b+64, 236000, 3115536)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	Fn9876(m, b+384, b+48, b+32, b+16, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
c:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 2608
	return
b:
	return
i:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	be = *(*float64)(unsafe.Add(a, uint32(b)+544))
	e = c + base.I32_trunc_sat_f64_u(be)
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	switch o + -10 {
	case 0:
		goto m
	case 1, 2, 3, 4:
		d = c
		goto a
	case 5:
		goto n
	case 6:
		goto o
	default:
	}
	if o != 23 {
		d = c
		goto a
	}
	if g != 195 {
		goto p
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	p = X
q:
	if p != 80 {
		d = c
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = C
	ax = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	D = 4681769439337644032
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	Z = Fn10130(m, b+208, b+192)
	a = m.M
	if Z == 0 {
		d = c
		goto a
	}
	q = 0
	bf = *(*float64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if az == 7 {
		goto r
	}
	h = q
s:
	if h == 0 {
		i = q
		goto t
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aa
t:
	if i == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[41])))
	if int32(uint32(l)>>16) != i {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	r = c + ab
	s = l & 65535
	t = s << 3
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aA
	bg = *(*float64)(unsafe.Add(a, uint32(r+t+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bg
u:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aM
	Fn10157(m, b+512, b+160, 133880, 3115392)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	Fn9876(m, b+384, b+144, b+128, b+112, b+96)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto c
h:
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(N+-1) {
		goto v
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l4)))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) != 1 {
		d = c
		goto a
	}
	goto c
w:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = K
	aV = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	L = 4681739752523694080
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	ao = Fn10130(m, b+320, b+304)
	a = m.M
	if ao == 0 {
		d = c
		goto a
	}
	goto h
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	Fn9162(m, b+384, b+176, 269432, 3115320)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto u
n:
	if g != 195 {
		goto x
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	w = ai
y:
	if w != 65 {
		d = c
		goto a
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	aF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	J = 4681450031209775104
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	ak = Fn10130(m, b+352, b+336)
	a = m.M
	if ak != 0 {
		goto h
	}
	d = c
	goto a
o:
	if g != 195 {
		goto z
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	v = af
A:
	switch v&65535 + -77 {
	case 0:
		goto B
	default:
		d = c
		goto a
	case 2:
		goto w
	}
m:
	if g != 195 {
		goto C
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	u = ac
D:
	if u != 73 {
		d = c
		goto a
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	aB = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aC
	F = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	ae = Fn10130(m, b+240, b+224)
	a = m.M
	if ae == 0 {
		d = c
		goto a
	}
	goto c
p:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	p = Y
	goto q
r:
	h = base.I32_trunc_sat_f64_u(bf)
	goto s
C:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	u = ad
	goto D
z:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	v = ag
	goto A
B:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	aD = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	H = 4681738103256252416
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	ah = Fn10130(m, b+272, b+256)
	a = m.M
	if ah == 0 {
		d = c
		goto a
	}
	goto c
x:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	w = aj
	goto y
v:
	if N == 0 {
		d = c
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	ap = Fn10003(m, b+288)
	a = m.M
	if ap != 0 {
		goto c
	}
	d = c
	goto a
j:
	j = base.I32_trunc_sat_f64_u(bh)
	goto k
e:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	Fn9162(m, b+384, b+80, 245448, 3115464)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn5271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, S, T, U, c, l, e, f, V, g, n, W, q, r, s int32
	var X, Y, Z, aa, ab, ac, ad, ae, t, h, af, i, o, ag, u, v int32
	var w, ah, ai, x, aj, ak, al, am, y, j, an, k, p, ao, z, A int32
	var B, ap, aq, C, ar, as, at int32
	var d, D, au, av, aw, ax, ay, az, E, F, G, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, H, I, aL, aM, aN, aO, aP, aQ, J, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, K, L, a2, a3, a4, a5 int64
	var a6, a7, N, a8, O, P, a9, ba, bb, bc, bd, be, Q int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn float64
	R = m.G0
	b = R - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(S-(b+480)) < 131073 {
		goto b
	}
	Fn8678(m, b+480)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	U = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	l = Fn10114(m, l1, 1)
	a = m.M
	e = c + l
	bf = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bf
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(D)
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto g
	}
	Fn10056(m, l)
	a = m.M
g:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = av
	bg = *(*float64)(unsafe.Add(a, uint32(l2)))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aw == 7 {
		goto h
	}
	f = 0
i:
	if f == 0 {
		g = U
		goto j
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = V
j:
	if g == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[42])))
	if int32(uint32(n)>>16) != g {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + W
	r = n & 65535
	s = r << 3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ax
	bh = *(*float64)(unsafe.Add(a, uint32(q+s+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bh
k:
	E = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	Y = *(*int32)(unsafe.Add(a, _consts[25]))
	Z = Fn10113(m, Y+1998, l)
	a = m.M
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(Z)
	aB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	aE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	Fn9870(m, b+464, b+320, b+304, b+288)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab == 0 {
		goto l
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	Fn9166(m, b+448, b+272, 129200, b+256, 3336792, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	Fn10157(m, b+352, b+240, 97528, 3336864)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	ae = Fn10129(m, b+224, 102504, 6)
	a = m.M
	if ae == 0 {
		goto m
	}
	t = 0
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aL == 7 {
		goto n
	}
	h = t
o:
	if h == 0 {
		i = t
		goto p
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = af
p:
	if i == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[43])))
	if int32(uint32(o)>>16) != i {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	u = c + ag
	v = o & 65535
	w = v << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	bj = *(*float64)(unsafe.Add(a, uint32(u+w+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bj
q:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aQ
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	x = c + ai
	bk = *(*float64)(unsafe.Add(a, uint32(x)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bk
	J = int64(*(*uint8)(unsafe.Add(a, uint32(x)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	aR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	Fn10157(m, b+368, b+192, 235240, 3337008)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	Fn9876(m, b+352, b+176, b+160, b+144, b+128)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
m:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	Fn10157(m, b+352, b+112, 97528, 3337080)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	am = Fn10129(m, b+96, 102424, 5)
	a = m.M
	if am == 0 {
		goto r
	}
	y = 0
	bl = *(*float64)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a2 == 7 {
		goto s
	}
	j = y
t:
	if j == 0 {
		k = y
		goto u
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = an
u:
	if k == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[44])))
	if int32(uint32(p)>>16) != k {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	z = c + ao
	A = p & 65535
	B = A << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a3
	bm = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bm
f:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a7
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	C = c + aq
	bn = *(*float64)(unsafe.Add(a, uint32(C)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bn
	N = int64(*(*uint8)(unsafe.Add(a, uint32(C)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	Fn10157(m, b+352, b+64, 237192, 3337224)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = P
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn9876(m, b+352, b+48, b+32, b+16, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
r:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 2528
	return
a:
	return
h:
	f = base.I32_trunc_sat_f64_u(bg)
	goto i
c:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = az
	Fn9162(m, b+352, b+336, 290880, 3336576)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto k
l:
	Fn10017(m, 42, 96824)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	h = base.I32_trunc_sat_f64_u(bi)
	goto o
d:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	Fn9162(m, b+352, b+208, 245448, 3336936)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto q
s:
	j = base.I32_trunc_sat_f64_u(bl)
	goto t
e:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	Fn9162(m, b+352, b+80, 245448, 3337152)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, Z, aa, r, c, ab, s, t, ac, ad, ae, af, ag, ah, ai int32
	var aj, u, ak, al, am, an, ao, ap int32
	var v, w, aq, f, x, y, ar, as, z, at, au, av, aw, k, ax, ay int64
	var l, A, B, az, aA, C, aB, aC, g, aD, aE, h, aF, aG, aH, D int64
	var E, aI, aJ, e, aK, i, aL, aM, aN, F, aO, aP, G, d, H, I int64
	var J, K, aQ, aR, L int64
	var aS, aT, N, O, n, P, Q, o, R, p, S, aU, q, T, U, j float64
	var V, W, X float64
	Y = m.G0
	b = Y - 2688
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+624)) < 131073 {
		goto i
	}
	Fn8678(m, b+624)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
i:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = v
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	c = r + l1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ab != 2 {
		goto j
	}
	aS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.I32_trunc_sat_f64_u(aS) != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 2688
	return
a:
	return
j:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = r + s
	aT = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(s)
	w = int64(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	aq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aq
	Fn10157(m, b+576, b+352, 474072, 4300080)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	x = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	Fn9870(m, b+544, b+336, b+320, b+304)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(z+-1) {
		goto n
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+544))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) != 1 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
f:
	Q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if l != 2 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(Q) != 1 {
		goto k
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	B = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = B
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	Fn9889(m, b+512, b+32, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(C+-1) {
		goto o
	}
	o = float64(0)
	R = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_gt(R, o)|base.F64_lt(R, o) != 1 {
		goto g
	}
	g = 7
	p = o
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = p
	aD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	goto b
d:
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	Fn10157(m, b+2672, b+272, 473592, 4300152)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	k = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = n
	if 1 < uint64(k+-1) {
		goto p
	}
	P = float64(0)
	if base.F64_gt(n, P)|base.F64_lt(n, P) == 1 {
		goto e
	}
	goto f
n:
	if z == 0 {
		goto d
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	ae = Fn10003(m, b+288)
	a = m.M
	if ae != 0 {
		goto e
	}
	goto d
p:
	if k == 0 {
		goto f
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	ag = Fn10003(m, b+256)
	a = m.M
	if ag == 0 {
		goto f
	}
	goto e
k:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	aE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	Fn8719(m, b+2672, b+240)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	h = base.I64_extend_i32_u(u) & 255
	S = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aU = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.F64_eq(aU, float64(0)) != 0 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	aF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	Fn9889(m, b+480, b+80, b+64)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(D+-1) {
		goto r
	}
	q = float64(0)
	T = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_gt(T, q)|base.F64_lt(T, q) == 1 {
		goto m
	}
	e = 7
	j = q
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = j
	aK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	goto b
g:
	g = 195
	p = float64(473696)
	goto l
o:
	if C == 0 {
		goto g
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	ai = Fn10003(m, b)
	a = m.M
	if ai == 0 {
		goto g
	}
	g = 7
	p = float64(0)
	goto l
q:
	if u&255 != 6 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(l1)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	aL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	Fn9870(m, b+464, b+144, b+128, b+112)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(F+-1) {
		goto t
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+464))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) != 1 {
		goto c
	}
u:
	L = 195
	X = float64(473696)
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*float64)(unsafe.Add(a, uint32(l0))) = X
	goto b
m:
	e = 195
	j = float64(473696)
	goto h
r:
	E = 7
	U = float64(0)
	if D == 0 {
		e = E
		j = U
		goto h
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	al = Fn10003(m, b+48)
	a = m.M
	if al == 0 {
		e = E
		j = U
		goto h
	}
	goto m
s:
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	I = 4691891818260856832
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	K = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	Fn9118(m, b+432, b+224, b+208, b+192, b+176)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	Fn10015(m, b+160)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = 7
	X = float64(0)
	goto v
t:
	if F == 0 {
		goto c
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	an = Fn10003(m, b+96)
	a = m.M
	if an != 0 {
		goto u
	}
	goto c
	goto c
}
func Fn5421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var B, b, C, D, k, l, f, e, E, F, G, H, n, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var c, o, p, aa, h, ab, ac, ad, ae, q, af, ag, i, ah, ai, aj int64
	var ak, r, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, d, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, s, t, g, u, v, w int64
	var x, aY, aZ int64
	var a0, a1, a2, j, y, z, A, a3 float64
	B = m.G0
	b = B - 2832
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+768)) < 131073 {
		goto d
	}
	Fn8678(m, b+768)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = 3
	f = Fn10114(m, l1, l)
	a = m.M
	e = k + f
	a0 = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = a0
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < uint32(l) {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, _consts[25]))
	F = Fn10113(m, E+2633, f)
	a = m.M
	G = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(F)
	Fn10056(m, f)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	n = k + H
	p = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	a1 = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	aa = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aa
	Fn10157(m, b+720, b+480, 429912, 3694056)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	ab = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ae
	Fn9870(m, b+752, b+464, b+448, b+432)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = a2
	q = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto g
	}
	Fn10056(m, f)
	a = m.M
g:
	af = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ag
	Fn10157(m, b+2816, b+416, 214544, 3694128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = j
	if 1 < uint64(i+-1) {
		goto h
	}
	y = float64(0)
	if base.F64_gt(j, y)|base.F64_lt(j, y) != 1 {
		goto b
	}
c:
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = t
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = u
	v = 4691145249865596928
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	x = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	Fn9118(m, b+608, b+352, b+336, b+320, b+304)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	Fn10015(m, b+288)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ak
	Fn10157(m, b+736, b+384, 214584, 3694200)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(r+-1) {
		goto i
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+736))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto c
	}
e:
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	Fn10157(m, b+2816, b+272, 428544, 3695136)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ap
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = a3
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	Fn10157(m, b+2816, b+256, 317016, 3695208)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	Fn10157(m, b+704, b+240, 214592, 3695280)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	Fn10157(m, b+688, b+224, 430904, 3695352)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	Fn10157(m, b+672, b+208, 130592, 3695424)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	Fn10157(m, b+656, b+192, 430920, 3695496)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	Fn10157(m, b+640, b+176, 430896, 3695568)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	Fn5422(m, b+496, b+160, f, b+144, b+128, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto j
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
k:
	m.G0 = b + 2832
	return
h:
	if i == 0 {
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ai
	L = Fn10003(m, b+400)
	a = m.M
	if L != 0 {
		goto c
	}
	goto b
i:
	if r == 0 {
		goto e
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = am
	O = Fn10003(m, b+368)
	a = m.M
	if O != 0 {
		goto c
	}
	goto e
j:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto k
}
func Fn6169(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, Z, aa, ab, ac, ad, ae, af, ag, y, n, ah, ai int32
	var z, aj, o, h, A, p, q, c, B, ak, al, C, am, an, ao, ap int32
	var aq, D, ar, f, as, E, F, at, i, au int32
	var j, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, r, G, aN, aO, aP, aQ, aR, aS, aT, aU, H, I, aV int64
	var J, aW, aX, aY, aZ, d, a0, s, K, a1, a2, t, a3, a4, u, e int64
	var L, N, a5, a6, g, a7, a8, a9, O, P, ba, bb, k, bc, bd, be int64
	var v, Q, bf, bg, bh, R, bi, w, x, S, T, l, U, V float64
	W = m.G0
	b = W - 2464
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+400)) < 131073 {
		goto j
	}
	Fn8678(m, b+400)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
j:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch Z + -11 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	Fn10157(m, b+2448, b+256, 293344, 5201232)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aE
k:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aG
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch ad + -11 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	Fn10157(m, b+2448, b+208, 293344, 5201304)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
l:
	v = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = v
	Q = *(*float64)(unsafe.Add(a, uint32(b)+384))
	G = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if G != 1 {
		goto t
	}
	if r != 1 {
		goto b
	}
	if base.F64_ne(Q, v) != 0 {
		goto b
	}
d:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = I
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aV
	z = 0
	J = I & 4294967295
	if J == 72 {
		o = z
		goto u
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	Fn9115(m, b+368, b+128)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	Fn10116(m, b+112)
	a = m.M
	bf = *(*float64)(unsafe.Add(a, uint32(b)+368))
	o = base.I32_trunc_sat_f64_u(bf)
u:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+384))
	A = base.I32_trunc_sat_f64_u(bg)
	p = h + A
	q = h + o
	c = z
m:
	if J != 72 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if B <= c {
		goto e
	}
	if uint32(B) <= uint32(c) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(ak) <= uint32(c) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+al+c<<3)))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto w
	}
	w = base.F64_reinterpret_i64(d)
	t = 1
n:
	l = w
	g = t
	f = c + 1
f:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = l
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn9886(m, b+304, b+48, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(O+-1) {
		goto x
	}
	E = 1
	U = *(*float64)(unsafe.Add(a, uint32(b)+304))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == E {
		c = f
		goto m
	}
	i = E
	k = 2
g:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if bc != 0 {
		goto y
	}
	if o == 0 {
		goto z
	}
y:
	Fn10117(m)
	a = m.M
	bd = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn9116(m, b+2448, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
z:
	if i == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
o:
	m.G0 = b + 2464
	return
a:
	return
p:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	Fn8796(m, b+2448, b+288)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aA
	goto k
q:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	Fn8760(m, b+384, b+272)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto k
r:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	Fn8796(m, b+2448, b+240)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto l
s:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aI
	Fn8760(m, b+2448, b+224)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto l
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto o
t:
	y = base.I32_wrap_i64(r)
	n = base.I32_wrap_i64(G)
	if n&-129 != 67 {
		goto B
	}
	if y&-129 == 67 {
		goto C
	}
B:
	if n != y {
		goto b
	}
	if n != 4 {
		goto D
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	ah = Fn10146(m, b+192, b+176)
	a = m.M
	if ah != 0 {
		goto b
	}
	goto d
D:
	if base.I32_trunc_sat_f64_u(Q) != base.I32_trunc_sat_f64_u(v) {
		goto b
	}
	goto d
C:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	ai = Fn10130(m, b+160, b+144)
	a = m.M
	if ai != 0 {
		goto d
	}
	goto b
e:
	i = 0
	k = 0
	goto g
v:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	Fn9207(m, b+2448, b+96)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	x = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(ao) < 3 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(ap) <= 2 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = *(*int64)(unsafe.Add(a, uint32(h+aq)+16))
	if e == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(e) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
i:
	N = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(N+-1) {
		goto F
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+320))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto e
	}
	l = x
	g = u
	f = c
	goto f
c:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(A)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	Fn9424(m, b+2448, b+64, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	w = bi
	t = a2
	goto n
w:
	if d&4398046511104 == 0 {
		goto G
	}
	C = b + 2448
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	R = bh
	s = a0
H:
	if base.I32_wrap_i64(s) != 0 {
		w = R
		t = s
		goto n
	}
	goto c
G:
	R = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	s = int64(uint64(d)>>43) & 255
	goto H
h:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = L
	goto i
E:
	if e&4398046511104 != 0 {
		D = b + 320
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto i
F:
	if N == 0 {
		l = x
		g = u
		f = c
		goto f
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	ar = Fn10003(m, b+80)
	a = m.M
	if ar != 0 {
		goto e
	}
	l = x
	g = u
	f = c
	goto f
x:
	F = 1
	P = 2
	if O == 0 {
		i = F
		k = P
		goto g
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	at = Fn10003(m, b+16)
	a = m.M
	if at != 0 {
		c = f
		goto m
	}
	i = F
	k = P
	goto g
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto o
}
func Fn7151(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aa, b, ab, ac, v, c, e, ad, f, p, ae, w, x, y, af, ag int32
	var z, g, ah, h, q, ai, A, B, C, aj, ak, D, i, al, j, r int32
	var am, E, F, G, an, ao, ap, H, k, aq, l, s, ar, I, J, K int32
	var as, at, L, n, au, o, t, av, N, O, P, aw, ax, ay, az int32
	var d, aA, aB, aC, aD, Q, R, aE, aF, aG, aH, aI, aJ, S, aK, T int64
	var U, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, u, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, V, W, ba, bb, bc int64
	var bd, be, bf, X, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, Y, Z, br, bs, bt, bu float64
	aa = m.G0
	b = aa - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ab-(b+352)) < 131073 {
		goto c
	}
	Fn8678(m, b+352)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aA == 7 {
		goto k
	}
	e = v
l:
	if e == 0 {
		f = v
		goto m
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ad
m:
	if f == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[45])))
	if int32(uint32(p)>>16) != f {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	w = c + ae
	x = p & 65535
	y = x << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	bm = *(*float64)(unsafe.Add(a, uint32(w+y+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bm
n:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	Fn10157(m, b+304, b+224, 263400, 3118920)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aF
	z = 0
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto o
	}
	g = z
p:
	if g == 0 {
		h = z
		goto q
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ah
q:
	if h == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[46])))
	if int32(uint32(q)>>16) != h {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	A = c + ai
	B = q & 65535
	C = B << 3
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	bo = *(*float64)(unsafe.Add(a, uint32(A+C+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = bo
r:
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	aK = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	if base.I32_wrap_i64(S) == 0 {
		goto s
	}
	T = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	U = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	aL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	Fn9166(m, b+272, b+192, 263400, b+176, 3119064, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aQ
	D = 0
	bp = *(*float64)(unsafe.Add(a, uint32(l1)))
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aR == 7 {
		goto t
	}
	i = D
u:
	if i == 0 {
		j = D
		goto v
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = al
v:
	if j == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[47])))
	if int32(uint32(r)>>16) != j {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	E = c + am
	F = r & 65535
	G = F << 3
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	bq = *(*float64)(unsafe.Add(a, uint32(E+G+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = bq
w:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	if 1 < uint64(u+-1) {
		goto x
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l2)))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		goto b
	}
g:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	Fn9870(m, b+272, b+128, b+112, b+96)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	H = 0
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a6 == 7 {
		goto y
	}
	k = H
z:
	if k == 0 {
		l = H
		goto A
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aq
A:
	if l == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[48])))
	if int32(uint32(s)>>16) != l {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	I = c + ar
	J = s & 65535
	K = J << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	bs = *(*float64)(unsafe.Add(a, uint32(I+K+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = bs
B:
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	Fn9881(m, l0, b+64, b+48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	L = 0
	bt = *(*float64)(unsafe.Add(a, uint32(l1)))
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bc == 7 {
		goto C
	}
	n = L
D:
	if n == 0 {
		o = L
		goto E
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = au
E:
	if o == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[49])))
	if int32(uint32(t)>>16) != o {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	N = c + av
	O = t & 65535
	P = O << 3
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bd
	bu = *(*float64)(unsafe.Add(a, uint32(N+P+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = bu
j:
	X = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	bg = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bg
	if base.I32_wrap_i64(X) == 0 {
		goto F
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	Fn9166(m, b+272, b+16, 263400, b, 3119352, 1)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		m.G0 = b + 2400
		return
	}
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(bl)
	goto l
d:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	Fn9162(m, b+336, b+240, 245536, 3118848)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(bn)
	goto p
e:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	Fn9162(m, b+272, b+208, 245536, 3118992)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto r
F:
	Fn10017(m, 42, 96824)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96824)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i = base.I32_trunc_sat_f64_u(bp)
	goto u
f:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aU
	Fn9162(m, b+272, b+160, 268080, 3119136)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto w
b:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4624070917402656768
	goto g
x:
	if u == 0 {
		goto b
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aZ
	ao = Fn10003(m, b+144)
	a = m.M
	if ao != 0 {
		goto g
	}
	goto b
y:
	k = base.I32_trunc_sat_f64_u(br)
	goto z
h:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	Fn9162(m, b+272, b+80, 277048, 3119208)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto B
C:
	n = base.I32_trunc_sat_f64_u(bt)
	goto D
i:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	Fn9162(m, b+272, b+32, 245536, 3119280)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn7165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var I, b, J, K, L, q, c, k, N, d, r, O, P, s, t, Q int32
	var e, u, R, S, T, U, V, W, X, Y, v, l, Z, aa int32
	var w, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, x, al, am, an, ao int64
	var ap, aq, ar, as, y, f, at, au, av, aw, ax, ay, az, aA, aB, z int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, A, aK, aL, B, aM, C, D, E int64
	var aN, aO, aP, aQ, aR, aS, g, aT, aU, aV, h, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5 int64
	var n, F, o, G, a6, p, H, a7, i, a8, a9, j float64
	I = m.G0
	b = I - 2592
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto h
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
h:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = w
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	Fn7161(m, b+496, l1, b+416, b+400, b+384, b+368)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	c = q + l1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+512)))
	n = *(*float64)(unsafe.Add(a, uint32(c)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = base.I64_extend_i32_u(k) & 255
	if 1 < uint32((k+-1)&255) {
		goto k
	}
	F = float64(0)
	if base.F64_gt(n, F)|base.F64_lt(n, F) == 1 {
		goto i
	}
j:
	p = *(*float64)(unsafe.Add(a, uint32(c)+184))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = p
	H = *(*float64)(unsafe.Add(a, uint32(l6)))
	z = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if z != 1 {
		goto l
	}
	if e != 1 {
		goto a
	}
	if base.F64_eq(H, p) != 0 {
		goto f
	}
a:
	i = *(*float64)(unsafe.Add(a, uint32(b)+496))
	g = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if g != 1 {
		goto m
	}
	if base.F64_eq(i, float64(-1)) != 0 {
		goto c
	}
m:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W != 72 {
		goto n
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = *(*int32)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(a8))))
	j = base.F64_convert_i32_u(X)
	h = 1
o:
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = g
	if g != 1 {
		goto p
	}
	if h != 1 {
		goto e
	}
	if base.F64_eq(i, j) != 0 {
		goto c
	}
e:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
q:
	m.G0 = b + 2592
	return
b:
	return
i:
	o = *(*float64)(unsafe.Add(a, uint32(c)+184))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = o
	G = *(*float64)(unsafe.Add(a, uint32(l6)))
	x = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if x != 1 {
		goto r
	}
	if d != 1 {
		goto d
	}
	if base.F64_ne(G, o) != 0 {
		goto d
	}
g:
	s = 632
	t = 640
s:
	a6 = *(*float64)(unsafe.Add(a, uint32(c+s)))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a6
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c+t))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	at = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	Fn9933(m, b+2576, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aB
	goto a
k:
	if k&255 == 0 {
		goto j
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ak
	N = Fn10003(m, b+352)
	a = m.M
	if N == 0 {
		goto j
	}
	goto i
d:
	s = 648
	t = 656
	goto s
r:
	r = base.I32_wrap_i64(x)
	if r&-129 != 67 {
		goto t
	}
	if d&127 == 67 {
		goto u
	}
t:
	if r != d {
		goto d
	}
	if d != 4 {
		goto v
	}
	al = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	O = Fn10146(m, b+336, b+320)
	a = m.M
	if O == 0 {
		goto g
	}
	goto d
u:
	ap = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	P = Fn10130(m, b+304, b+288)
	a = m.M
	if P != 0 {
		goto g
	}
	goto d
v:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(o) {
		goto g
	}
	goto d
f:
	A = int64(*(*uint32)(unsafe.Add(a, uint32(b)+504)))
	if A == 1 {
		C = A
		goto w
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	Fn9067(m, b+2576, b+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aM
	C = B & 4294967295
w:
	if base.I32_wrap_i64(C) != 4 {
		goto x
	}
	D = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	Fn9085(m, b+448, b+112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	Fn9070(m, b+2576, 0, b+96, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aS
	goto a
l:
	u = base.I32_wrap_i64(z)
	if u&-129 != 67 {
		goto y
	}
	if e&127 == 67 {
		goto z
	}
y:
	if u != e {
		goto a
	}
	if e != 4 {
		goto A
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	R = Fn10146(m, b+192, b+176)
	a = m.M
	if R == 0 {
		goto f
	}
	goto a
z:
	aG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	S = Fn10130(m, b+160, b+144)
	a = m.M
	if S == 0 {
		goto a
	}
	goto f
A:
	if base.I32_trunc_sat_f64_u(H) == base.I32_trunc_sat_f64_u(p) {
		goto f
	}
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_add(a7, float64(1))
	goto a
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto q
n:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	Fn9872(m, b+2576, b+64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	j = a9
	h = aV
	goto o
p:
	v = base.I32_wrap_i64(h)
	l = base.I32_wrap_i64(g)
	if l&-129 != 67 {
		goto B
	}
	if v&-129 == 67 {
		goto C
	}
B:
	if l != v {
		goto e
	}
	if l != 4 {
		goto D
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	Z = Fn10146(m, b+48, b+32)
	a = m.M
	if Z == 0 {
		goto c
	}
	goto e
D:
	if base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(j) {
		goto c
	}
	goto e
C:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	aa = Fn10130(m, b+16, b)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
	goto c
}
func Fn7257(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ac, b, ad, ae, s, c, f, af, g, o, ag, t, u, v, ah, ai int32
	var aj, ak, al, am, w, x, h, an, i, p, ao, y, z, A, ap, aq int32
	var ar, as, at, au, B, C, j, av, k, q, aw, D, E, F, ax, ay int32
	var az, aA, aB, aC, G, H, l, aD, n, r, aE, I, J, K, aF, aG int32
	var aH, aI, aJ, aK, L, N, e, O, aL, aM int32
	var d, aN, aO, aP, aQ, P, Q, aR, aS, aT, aU, aV, aW, R, S, aX int64
	var aY, aZ, a0, a1, a2, T, U, a3, a4, a5, a6, a7, a8, V, W, a9 int64
	var ba, X, bb, bc, bd int64
	var be, bf, bg, bh, Y, bi, bj, bk, bl, Z, bm, bn, bo, bp, aa, bq float64
	var br, bs, bt, ab, bu float64
	ac = m.G0
	b = ac - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ad-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	s = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	be = *(*float64)(unsafe.Add(a, uint32(l1)))
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN == 7 {
		goto g
	}
	f = s
h:
	if f == 0 {
		g = s
		goto i
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = af
i:
	if g == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[50])))
	if int32(uint32(o)>>16) != g {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	t = c + ag
	u = o & 65535
	v = u << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aO
	bf = *(*float64)(unsafe.Add(a, uint32(t+v+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = bf
j:
	P = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Fn10157(m, b+352, b+192, 261336, 3082560)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if aj != 72 {
		goto k
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+352))
	ak = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bg))))
	w = 1
	Y = base.F64_convert_i32_u(ak)
l:
	x = 0
	bi = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aT == 7 {
		goto m
	}
	h = x
n:
	if h == 0 {
		i = x
		goto o
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = an
o:
	if i == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[51])))
	if int32(uint32(p)>>16) != i {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	y = c + ao
	z = p & 65535
	A = z << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	bj = *(*float64)(unsafe.Add(a, uint32(y+A+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = bj
p:
	R = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	Fn10157(m, b+320, b+144, 267592, 3082704)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ar != 72 {
		goto q
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+320))
	as = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bk))))
	B = 1
	Z = base.F64_convert_i32_u(as)
r:
	C = 0
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aZ == 7 {
		goto s
	}
	j = C
t:
	if j == 0 {
		k = C
		goto u
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = av
u:
	if k == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[52])))
	if int32(uint32(q)>>16) != k {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	D = c + aw
	E = q & 65535
	F = E << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a0
	bn = *(*float64)(unsafe.Add(a, uint32(D+F+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = bn
v:
	T = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	Fn10157(m, b+288, b+96, 97064, 3082848)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if az != 72 {
		goto w
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aA = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bo))))
	G = 1
	aa = base.F64_convert_i32_u(aA)
x:
	H = 0
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a5 == 7 {
		goto y
	}
	l = H
z:
	if l == 0 {
		n = H
		goto A
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aD
A:
	if n == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[53])))
	if int32(uint32(r)>>16) != n {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	I = c + aE
	J = r & 65535
	K = J << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a6
	br = *(*float64)(unsafe.Add(a, uint32(I+K+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = br
B:
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	Fn10157(m, b+256, b+48, 97064, 3082992)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if aH != 72 {
		goto C
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+256))
	aI = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bs))))
	L = 1
	ab = base.F64_convert_i32_u(aI)
D:
	N = 4
	Fn9120(m, l0, N)
	a = m.M
	bu = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = c + base.I32_trunc_sat_f64_u(bu)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = Z
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = Y
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = aa
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = ab
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	if O != 0 {
		goto E
	}
	aL = Fn10115(m, 268264)
	a = m.M
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(aL)
	bb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9394(m, b+240, b+16, 2213520, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
F:
	m.G0 = b + 2432
	return
a:
	return
g:
	f = base.I32_trunc_sat_f64_u(be)
	goto h
c:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	Fn9162(m, b+240, b+208, 268120, 3082488)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto j
k:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	Fn9872(m, b+240, b+176)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+248)))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+240))
	w = am
	Y = bh
	goto l
m:
	h = base.I32_trunc_sat_f64_u(bi)
	goto n
d:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	Fn9162(m, b+240, b+160, 268136, 3082632)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto p
q:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	Fn9872(m, b+240, b+128)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+248)))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+240))
	B = au
	Z = bl
	goto r
s:
	j = base.I32_trunc_sat_f64_u(bm)
	goto t
e:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a2
	Fn9162(m, b+240, b+112, 245368, 3082776)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto v
w:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	Fn9872(m, b+240, b+80)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+248)))
	bp = *(*float64)(unsafe.Add(a, uint32(b)+240))
	G = aC
	aa = bp
	goto x
y:
	l = base.I32_trunc_sat_f64_u(bq)
	goto z
f:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	Fn9162(m, b+240, b+64, 268152, 3082920)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto B
C:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	Fn9872(m, b+240, b+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+248)))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+240))
	L = aK
	ab = bt
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(O)
	goto F
}
func Fn7272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, b, ag, ah, ai, aj, ak, y, al, am, an, z, ao, ap, aq, A int32
	var ar, B, C, as, D, E, r, n, at, au, av, aw, f, F, ax, o int32
	var G, ay int32
	var e, H, az, aA, I, J, aB, aC, K, aD, aE, L, N, aF, aG, s int64
	var aH, O, P, aI, aJ, aK, aL, aM, aN, Q, R, aO, aP, t, aQ, S int64
	var T, aR, aS, aT, aU, aV, aW, U, aX, V, h, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6 int64
	var a7, a8, W, X, a9, ba, Y, p, bb, bc, Z, q, u, d, aa, ab float64
	var g, c, ac, ad, v, ae, w, i, j, k, l, x float64
	af = m.G0
	b = af - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ag-(b+512)) < 131073 {
		goto d
	}
	Fn8678(m, b+512)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	Fn9878(m, b+496, b+320, b+304)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if base.I32_wrap_i64(I) != 4 {
		goto e
	}
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	K = 4645040803167600640
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	Fn9070(m, b+480, 3, b+272, b+256)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	X = a7
f:
	L = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	Fn9878(m, b+400, b+240, b+224)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	aH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	if base.I32_wrap_i64(s) != 4 {
		goto g
	}
	O = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = O
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	aI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Fn9070(m, b+400, 3, b+192, b+176)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aL
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	p = a9
h:
	Q = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Q
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	Fn9878(m, b+400, b+160, b+144)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aQ
	if base.I32_wrap_i64(t) != 4 {
		goto i
	}
	S = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	Fn9070(m, b+400, 3, b+112, b+96)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aU
	bb = *(*float64)(unsafe.Add(a, uint32(b)+480))
	q = bb
j:
	u = base.F64_add(p, q)
	if base.F64_gt(u, float64(1)) == 0 {
		d = p
		aa = q
		goto k
	}
	d = base.F64_div(p, u)
	aa = base.F64_div(q, u)
k:
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	ab = base.F64_mul(X, float64(6))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ab
	aX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	g = base.F64_sub(float64(1), aa)
	Fn9075(m, b+400, b+80)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ac = base.F64_sub(ab, c)
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
m:
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = V
	if C&1 != 0 {
		goto n
	}
	w = ac
o:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = d
	i = base.F64_add(d, base.F64_mul(base.F64_sub(g, d), w))
	if base.F64_eq(c, float64(6)) != 0 {
		goto c
	}
	if base.F64_eq(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(1)) != 0 {
		goto p
	}
	j = i
	k = d
	l = g
b:
	as = 3
	D = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[56]))))
	r = D * 12
	n = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57])))
	at = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[58])))
	if uint32(at) <= uint32(n) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57]))) = n + E
	au = *(*int32)(unsafe.Add(a, _consts[59]))
	av = 72
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(n)>>4)))) = uint8(av)
	f = n
r:
	F = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	o = ax + f
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	x = float64(255)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_mul(j, x)
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	G = 0
	Fn10112(m, f, G, b+64)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_mul(l, x)
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	Fn10112(m, f, 1, b+48)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_mul(k, x)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	Fn10112(m, f, 2, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(f)
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ay == G {
		goto s
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn10004(m, l0, b+16, b)
	a = m.M
t:
	m.G0 = b + 2560
	return
a:
	return
e:
	if I == 1 {
		y = b + 496
		goto u
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aE
	Fn9067(m, b+400, b+288)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	y = b + 400
u:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	a8 = *(*float64)(unsafe.Add(a, uint32(y)))
	W = base.F64_div(a8, float64(360))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = W
	X = W
	goto f
g:
	if s == 1 {
		z = b + 496
		goto v
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	Fn9067(m, b+400, b+208)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	z = b + 400
v:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	ba = *(*float64)(unsafe.Add(a, uint32(z)))
	Y = base.F64_div(ba, float64(100))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = Y
	p = Y
	goto h
i:
	if t == 1 {
		A = b + 496
		goto w
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aW
	Fn9067(m, b+400, b+128)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	A = b + 400
w:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	bc = *(*float64)(unsafe.Add(a, uint32(A)))
	Z = base.F64_div(bc, float64(100))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = Z
	q = Z
	goto j
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		B = 0
		goto x
	}
	ad = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), ad)), c)
	if base.F64_lt(v, float64(0)) != 0 {
		goto y
	}
	ae = v
z:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
x:
	C = B
	goto m
y:
	ae = base.F64_add(v, ad)
	goto z
n:
	w = base.F64_sub(float64(1), ac)
	goto o
c:
	j = g
	k = d
	l = i
	goto b
p:
	if base.F64_ne(c, float64(2)) == 0 {
		j = d
		k = i
		l = g
		goto b
	}
	if base.F64_ne(c, float64(3)) == 0 {
		j = d
		k = g
		l = i
		goto b
	}
	if base.F64_ne(c, float64(4)) == 0 {
		j = i
		k = g
		l = d
		goto b
	}
	if base.F64_ne(c, float64(5)) != 0 {
		goto c
	}
	j = g
	k = i
	l = d
	goto b
q:
	aw = Fn10019(m, E, 72)
	a = m.M
	f = aw
	goto r
s:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	goto t
}
func Fn7273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var D, a, E, F, f, d, G, g, H, I, J, h, K, L, N, O int32
	var P, Q, R, S, T, U int32
	var c, i, j, V, W, X, Y, Z, aa, ab, k, l, ac, ad, ae, af int64
	var ag, ah, ai, n, o, p, aj, ak, q, al, am, an, ao, r, s, ap int64
	var aq, ar, t, as, at, au, av, aw, ax, u, v, ay, az, w, aA, aB int64
	var aC, aD, x, y, aE, aF, aG, aH, aI, aJ, aK, aL, z, A, e, aM int64
	var aN, B, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, aY, C, aZ, a0, a1, a2, a3 float64
	D = m.G0
	a = D - 2736
	m.G0 = a
	if 33030144 <= uint32(a+672) {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(E-(a+672)) < 131073 {
		goto b
	}
	Fn8678(m, a+672)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	d = f + l1
	i = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = i
	aU = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = aU
	if i != 6 {
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(d)))
	g = f + G
	aV = *(*float64)(unsafe.Add(b, uint32(g)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = aV
	j = int64(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = j
	V = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = j
	X = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = Z
	Fn8974(m, a+2720, a+256, a+240, a+224)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	aY = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ai
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = aY
	n = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = n
	C = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = C
	if n != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = base.F64_add(C, float64(38))
f:
	an = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ao
	Fn9072(m, a+544, a+176)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = r
	s = 1
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = s
	ap = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = s
	a0 = *(*float64)(unsafe.Add(b, uint32(a)+544))
	ar = *(*int64)(unsafe.Add(b, uint32(a)+552))
	Fn9878(m, a+2720, a+160, a+144)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	t = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = a1
	if t&4294967167 != 67 {
		goto h
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = at
i:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ax
	u = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = u
	v = 1
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = v
	ay = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = v
	Fn9878(m, a+2720, a+112, a+96)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	w = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = w
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = a2
	if w&4294967167 != 67 {
		goto j
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aB
k:
	x = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = x
	y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = y
	aE = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	a3 = *(*float64)(unsafe.Add(b, uint32(a)+544))
	aG = *(*int64)(unsafe.Add(b, uint32(a)+552))
	Fn9878(m, a+608, a+64, a+48)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+616))
	if aH&4294967167 != 67 {
		goto l
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = aJ
m:
	z = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = A
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = 4693256724507787264
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ar
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = 4693256587068833792
	aM = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = e
	B = 4687712299685773312
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aG
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = 4691462596409163776
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = A
	Fn10143(m, a+576, 9, a+352)
	b = m.M
	U = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if U == 0 {
		goto n
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aR
	Fn10004(m, l0, a+16, a)
	b = m.M
o:
	m.G0 = a + 2736
	return
a:
	return
c:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ab
	Fn10157(m, a+2720, a+336, 26152, 6257328)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = aW
	k = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	J = *(*int32)(unsafe.Add(b, uint32(d)))
	h = f + J
	l = int64(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	aX = *(*float64)(unsafe.Add(b, uint32(h)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = l
	ac = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = k
	ae = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ah
	Fn9876(m, a+2720, a+320, a+304, a+288, a+272)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
e:
	o = 4630544841867001856
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = o
	p = 1
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = p
	aj = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ak
	Fn9558(m, a+2720, a+208, a+192)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	q = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = q
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = aZ
	if q&4294967167 != 67 {
		goto f
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = am
	goto g
h:
	au = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = av
	Fn9072(m, a+544, a+128)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
j:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aD
	Fn9072(m, a+544, a+80)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto k
l:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aL
	Fn9072(m, a+2720, a+32)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto m
n:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aT
	goto o
}
func Fn7550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var y, b, z, A, i, e, c, B, C, D, E, F, j, G, H, k int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	var d, l, n, o, X, Y, Z, aa, p, ab, ac, q, ad, r, s, ae int64
	var af, t, h, ag, ah, ai, aj, ak, al, am, an, f, ao, ap, aq, ar int64
	var as, at, u, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, g, aM, aN, aO, aP, v, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, w, x, a7 float64
	y = m.G0
	b = y - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+624)) < 131073 {
		goto d
	}
	Fn8678(m, b+624)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn10114(m, l2, 5)
	a = m.M
	c = i + e
	aZ = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aZ
	l = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	a0 = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = a0
	n = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if o == 0 {
		goto e
	}
	if o != 7 {
		goto k
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(a1) == 0 {
		goto e
	}
k:
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Y
	Fn10157(m, b+608, b+448, 437760, 4460064)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aa
	Fn10157(m, b+592, b+432, 437976, 4460136)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	p = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = a2
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto l
	}
	Fn10056(m, e)
	a = m.M
l:
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	Fn10157(m, b+528, b+416, 438000, 4460208)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	q = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = a3
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto m
	}
	Fn10056(m, e)
	a = m.M
m:
	ad = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if ad != 1 {
		goto n
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(E)
	a4 = *(*float64)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_add(a4, float64(1))
f:
	h = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if h == 0 {
		goto g
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	j = base.I32_trunc_sat_f64_u(a6)
	if h != 7 {
		goto o
	}
	if j == 0 {
		goto g
	}
o:
	G = *(*int32)(unsafe.Add(a, _consts[25]))
	H = Fn10113(m, G+4729, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(H)
	k = base.I32_wrap_i64(h)
	if k == 81 {
		goto p
	}
	if k != 72 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(i+j)+12))
	if I == 0 {
		goto r
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	Fn10157(m, b+560, b+224, 97256, 4460424)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	Fn9870(m, b+528, b+208, b+192, b+176)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	v = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a7
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn7545(m, b+608, b, b+48, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W == 0 {
		goto s
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn10004(m, l0, b+16, b)
	a = m.M
t:
	m.G0 = b + 2672
	return
a:
	return
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	aM = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	Fn9106(m, b+528, b+272, b+256, b+240)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
g:
	Fn10017(m, 42, 97192)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96968)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	r = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = r
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	ae = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	Fn9558(m, b+528, b+400, b+384)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	t = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = a5
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
	goto f
q:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	Fn10157(m, b+544, b+112, 97256, 6253152)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	Fn9870(m, b+528, b+96, b+80, b+64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
p:
	as = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = at
	Fn8778(m, b+480, b+368)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(u+-1) {
		goto u
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+480))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto h
	}
	goto c
r:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	ao = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	Fn8733(m, b+528, b+160, b+144, b+128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
h:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	Fn10157(m, b+560, b+336, 97256, 4460496)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	Fn9870(m, b+528, b+320, b+304, b+288)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
u:
	if u == 0 {
		goto c
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = av
	N = Fn10003(m, b+352)
	a = m.M
	if N == 0 {
		goto c
	}
	goto h
s:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto t
}
func Fn7870(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, b, af, ag, u, c, e, ah, f, p, ai, v, w, x, aj, ak int32
	var y, g, al, h, q, am, z, A, B, an, ao, C, i, ap, j, r int32
	var aq, D, E, F, ar, as, G, k, at, l, s, au, H, I, J, av int32
	var aw, ax, K, n, ay, o, t, az, L, N, O, aA, aB int32
	var d, aC, aD, aE, aF, P, Q, aG, aH, aI, aJ, aK, aL, R, S, T int64
	var U, aM, aN, aO, aP, V, W, aQ, aR, aS, aT, aU, aV, aW, aX, X int64
	var Y, aY, aZ, a0, a1, a2, a3, Z, a4, a5, a6, a7, a8, a9, ba, bb int64
	var aa, ab, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, ac, ad, bs, bt float64
	ae = m.G0
	b = ae - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(af-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = *(*float64)(unsafe.Add(a, uint32(l1)))
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aC == 7 {
		goto k
	}
	e = u
l:
	if e == 0 {
		f = u
		goto m
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ah
m:
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[60])))
	if int32(uint32(p)>>16) != f {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + ai
	w = p & 65535
	x = w << 3
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	bl = *(*float64)(unsafe.Add(a, uint32(v+x+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bl
n:
	P = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Fn10157(m, b+384, b+288, 262944, 3285888)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aH
	y = 0
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aI == 7 {
		goto o
	}
	g = y
p:
	if g == 0 {
		h = y
		goto q
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = al
q:
	if h == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[61])))
	if int32(uint32(q)>>16) != h {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	z = c + am
	A = q & 65535
	B = A << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aJ
	bn = *(*float64)(unsafe.Add(a, uint32(z+B+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bn
r:
	R = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	Fn10157(m, b+336, b+256, 262992, 3286032)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T
	C = 0
	bo = *(*float64)(unsafe.Add(a, uint32(l1)))
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aM == 7 {
		goto s
	}
	i = C
t:
	if i == 0 {
		j = C
		goto u
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ap
u:
	if j == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[62])))
	if int32(uint32(r)>>16) != j {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	D = c + aq
	E = r & 65535
	F = E << 3
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	bp = *(*float64)(unsafe.Add(a, uint32(D+F+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bp
v:
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	Fn9870(m, b+352, b+224, b+208, b+192)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	G = 0
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aU == 7 {
		goto w
	}
	k = G
x:
	if k == 0 {
		l = G
		goto y
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = at
y:
	if l == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[63])))
	if int32(uint32(s)>>16) != l {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	H = c + au
	I = s & 65535
	J = I << 3
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	br = *(*float64)(unsafe.Add(a, uint32(H+J+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = br
z:
	X = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aY
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
	Fn9876(m, b+320, b+160, b+144, b+128, b+112)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(Z+-1) {
		goto A
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+320))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto g
	}
h:
	K = 0
	bs = *(*float64)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a8 == 7 {
		goto B
	}
	n = K
C:
	if n == 0 {
		o = K
		goto D
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = ay
D:
	if o == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[64])))
	if int32(uint32(t)>>16) != o {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	L = c + az
	N = t & 65535
	O = N << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a9
	bt = *(*float64)(unsafe.Add(a, uint32(L+O+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bt
j:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	be = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	bg = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
E:
	m.G0 = b + 2480
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(bk)
	goto l
c:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	Fn9162(m, b+416, b+304, 245536, 3285816)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(bm)
	goto p
d:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	Fn9162(m, b+336, b+272, 245536, 3285960)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto r
s:
	i = base.I32_trunc_sat_f64_u(bo)
	goto t
e:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	Fn9162(m, b+336, b+240, 289992, 3286104)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto v
w:
	k = base.I32_trunc_sat_f64_u(bq)
	goto x
f:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	Fn9162(m, b+336, b+176, 289696, 3286176)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto z
g:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto E
A:
	if Z == 0 {
		goto h
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	ax = Fn10003(m, b+96)
	a = m.M
	if ax == 0 {
		goto h
	}
	goto g
B:
	n = base.I32_trunc_sat_f64_u(bs)
	goto C
i:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	Fn9162(m, b+336, b+80, 279736, 3286248)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn8264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, g, l, f, d, I, n, J, K, o, p, L, k int32
	var N, O, P, q, r, Q, R, S, T, U, h, i, s, V, W, X int32
	var Y, Z, aa, ab, ac, ad int32
	var c, t, u, v, ae, w, x, af, ag, ah, ai, aj, ak, al, am, an int64
	var y, ao, z, ap, aq, ar, A, as, at, au, av, j, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, aF, aG, B, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, C, D, aU, aV, aW, aX, E int64
	var aY, aZ, a0, a1, e, a2, a3 float64
	F = m.G0
	b = F - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+512)) < 131073 {
		goto d
	}
	Fn8678(m, b+512)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	l = 3
	f = Fn10114(m, l1, l)
	a = m.M
	d = g + f
	aY = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < uint32(l) {
		goto g
	}
	Fn10056(m, f)
	a = m.M
g:
	aZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aZ
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto h
	}
	Fn10056(m, f)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	n = g + I
	v = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[65]))))
	a0 = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	ae = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	Fn10157(m, b+464, b+368, 127168, 5525160)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	af = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	Fn9876(m, b+400, b+352, b+336, b+320, b+304)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(o)
	p = g + o
	al = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[67]))))
	a1 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	Fn10157(m, b+400, b+288, 3152, 5525232)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	ao = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ao
	k = base.I32_wrap_i64(y)
	switch k {
	case 0:
		goto i
	case 1:
		e = float64(216)
		goto b
	case 2:
		goto j
	case 3:
		goto e
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	default:
	}
	if k == 67 {
		goto n
	}
	if k != 195 {
		goto e
	}
n:
	e = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = e
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	ap = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	Fn9290(m, b+400, b+272, b+256)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	A = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a2
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto o
	}
	Fn10056(m, f)
	a = m.M
o:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	Fn10157(m, b+496, b+240, 721928, 5525304)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = av
	Fn10157(m, b+480, b+224, 747752, 5525376)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	aw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aw
	if j == 0 {
		goto f
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	q = base.I32_trunc_sat_f64_u(a3)
	if j != 7 {
		goto p
	}
	if q == 0 {
		goto f
	}
p:
	r = *(*int32)(unsafe.Add(a, _consts[25]))
	Q = Fn10113(m, r+6086, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Q)
	if base.I32_wrap_i64(j) != 72 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(g+q)+12))
	if R == 0 {
		goto r
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	Fn10157(m, b+432, b+144, 111680, 5526240)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	Fn9870(m, b+400, b+128, b+112, b+96)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	Fn10157(m, b+400, b+32, 721928, 5526312)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	Z = Fn10113(m, r+6087, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if aa == 0 {
		goto s
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	Fn9166(m, b+448, b+16, 721656, b, 5527536, 1)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		E = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
		*(*int64)(unsafe.Add(a, uint32(l0))) = E
		m.G0 = b + 2560
		return
	}
a:
	return
j:
	e = float64(96584)
	goto b
e:
	e = float64(111656)
	goto b
k:
	e = float64(96632)
	goto b
l:
	e = float64(96616)
	goto b
m:
	e = float64(96600)
	goto b
i:
	e = float64(536)
	goto b
s:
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
	Fn10017(m, 42, 97192)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	Fn10157(m, b+416, b+208, 111680, 6294480)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	Fn9870(m, b+400, b+192, b+176, b+160)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
r:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	h = Fn10049(m, U, 72)
	a = m.M
	i = g + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	s = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	aF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	Fn10109(m, h, s, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(h)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	Fn9301(m, b+400, b+64, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, b, ae, af, t, ag, u, c, v, f, ah, g, n, ai, w, x int32
	var y, aj, z, h, ak, i, o, al, A, B, C, am, an, ao, ap, D int32
	var aq, ar, as, E, j, at, k, p, au, F, G, H, av, aw, d, I int32
	var ax, ay, az, aA int32
	var e, J, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, K, L, aL, N int64
	var aM, aN, O, aO, aP, aQ, aR, aS, P, aT, aU, aV, aW, q, r, Q int64
	var l, R, aX, aY, S, aZ, T, U, V, W, a0, a1, a2, a3, X, Y int64
	var a4, a5, a6, a7, Z int64
	var aa, a8, a9, ba, bb, bc, s, bd, ab, ac, be, bf, bg float64
	ad = m.G0
	b = ad - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+480)) < 131073 {
		goto d
	}
	Fn8678(m, b+480)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	aa = *(*float64)(unsafe.Add(a, uint32(l3)))
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if J != 1 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if base.F64_ne(aa, float64(37)) != 0 {
		d = t
		goto b
	}
	c = t
j:
	v = 0
	a8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aB == 7 {
		goto k
	}
	f = v
l:
	if f == 0 {
		g = v
		goto m
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ah
m:
	if g == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[69])))
	if int32(uint32(n)>>16) != g {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	w = c + ai
	x = n & 65535
	y = x << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aC
	a9 = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = a9
n:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aG
	z = 0
	ba = *(*float64)(unsafe.Add(a, uint32(l2)))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aH == 7 {
		goto o
	}
	h = z
p:
	if h == 0 {
		i = z
		goto q
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ak
q:
	if i == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[70])))
	if int32(uint32(o)>>16) != i {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	A = c + al
	B = o & 65535
	C = B << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aI
	bb = *(*float64)(unsafe.Add(a, uint32(A+C+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bb
r:
	K = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	Fn10157(m, b+432, b+272, 125312, 3635952)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if aL != 1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	bc = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_add(bc, float64(1))
t:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if ap != 195 {
		goto c
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if aO != 1 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_ge(s, float64(0)) == 0 {
		goto c
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+464))
	D = c + base.I32_trunc_sat_f64_u(bd)
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	if base.F64_lt(s, base.F64_convert_i32_s(aq)) == 0 {
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(D+base.I32_trunc_sat_f64_u(s))+4)))
	ac = base.F64_convert_i32_u(ar)
u:
	if base.F64_ne(ac, float64(37)) != 0 {
		d = c
		goto b
	}
v:
	E = 0
	be = *(*float64)(unsafe.Add(a, uint32(l2)))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aT == 7 {
		goto w
	}
	j = E
x:
	if j == 0 {
		k = E
		goto y
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = at
y:
	if k == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[71])))
	if int32(uint32(p)>>16) != k {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	F = c + au
	G = p & 65535
	H = G << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aU
	bf = *(*float64)(unsafe.Add(a, uint32(F+H+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bf
h:
	q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	Q = 4638918722424143872
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	R = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	Fn9876(m, b+400, b+48, b+32, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
z:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	m.G0 = b + 2528
	return
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(l1)
	I = d + l1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	bg = *(*float64)(unsafe.Add(a, uint32(I)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	Fn10157(m, b+400, b+192, 376, 3636096)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	Fn8763(m, b+336, b+176)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = 4688296415238029312
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	Fn9218(m, b+400, b+160, b+144, b+128)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	Fn9870(m, b+400, b+112, b+96, b+80)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto z
i:
	if base.I32_wrap_i64(J) != 1 {
		ag = *(*int32)(unsafe.Add(a, _consts[1]))
		d = ag
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if base.I32_trunc_sat_f64_u(aa) != 37 {
		d = u
		goto b
	}
	c = u
	goto j
k:
	f = base.I32_trunc_sat_f64_u(a8)
	goto l
e:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aE
	Fn9162(m, b+400, b+304, 45304, 3635808)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto n
o:
	h = base.I32_trunc_sat_f64_u(ba)
	goto p
f:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
	Fn9162(m, b+400, b+288, 245536, 3635880)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto r
s:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	aM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aN
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	Fn9558(m, b+416, b+256, b+240)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto t
A:
	if base.I32_wrap_i64(P) != 1 {
		d = c
		goto b
	}
	if base.I32_trunc_sat_f64_u(ab) != 37 {
		d = c
		goto b
	}
	goto v
c:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	Fn9869(m, b+400, b+224, b+208)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+400))
	P = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if P != 1 {
		goto A
	}
	ac = ab
	goto u
w:
	j = base.I32_trunc_sat_f64_u(be)
	goto x
g:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	Fn9162(m, b+400, b+64, 265416, 3636024)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn8774(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, u, o, v, w, V, W, X, d, Y, Z, aa, ab, x, y, ac int64
	var ad, p, z, A, ae, af, ag, e, ah, ai, aj, ak, B, al, C, am int64
	var an, D, ao, ap, aq, ar, as, at, au, av, aw, E, ax, ay, h, az int64
	var aA, F, c, aB, q, G, H, aC, aD, aE, f, aF, aG, aH, aI, I int64
	var J, aJ, aK, aL, aM, aN, aO, K, aP, aQ int64
	var aR, b, L, aS, N, aT, aU, aV, O, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, P, a4, a5, Q, a6, a7 int32
	var r, a8, i, s, a9, j, R, S, ba, k, bb, t, bc, l, n, T float64
	var U float64
	g = 0
	aR = m.G0
	b = aR - 480
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	L = base.I32_wrap_i64(u)
	if L != 33 {
		goto o
	}
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(o) != 7 {
		d = o
		i = r
		goto e
	}
	if base.I32_trunc_sat_f64_u(r) == 0 {
		d = o
		i = r
		goto e
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	w = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = w
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	Fn9293(m, b+448, b+64, b+48)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	X = *(*int64)(unsafe.Add(a, uint32(b)+456))
	d = X
	i = a8
e:
	N = base.I32_wrap_i64(d)
	if N != 5 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = i
f:
	x = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = y
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn8775(m, l0, b+16, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
b:
	m.G0 = b + 480
	return
o:
	if 11 < uint32(L+-80) {
		goto g
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(p) != 7 {
		j = s
		e = p
		goto h
	}
	if base.I32_trunc_sat_f64_u(s) == 0 {
		j = s
		e = p
		goto h
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	A = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = A
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	Fn9293(m, b+448, b+352, b+336)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+456))
	j = a9
	e = ag
h:
	O = base.I32_wrap_i64(e)
	if O != 5 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = j
i:
	B = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	al = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = al
	if B&4294967167 == 67 {
		goto r
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = C
s:
	D = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	ao = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ao
	if base.I32_wrap_i64(D) != 1 {
		goto g
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	Fn9227(m, l0, b+96, b+80)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		goto b
	}
a:
	return
p:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = i
	if N&-129 == 67 {
		Y = *(*int64)(unsafe.Add(a, uint32(b)+472))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
		Z = *(*int64)(unsafe.Add(a, uint32(b)+464))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = Z
		goto f
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn9072(m, b+448, b+32)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto f
g:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	Fn9316(m, b+384, b+288, b+272)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(E+-1) {
		goto t
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+384))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto j
	}
k:
	ba = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = u
	k = ba
c:
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aA
	Fn8752(m, b+464, b+240)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if base.I32_wrap_i64(F) == 0 {
		goto u
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bb
v:
	c = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c
	aB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aB
	if base.I32_wrap_i64(c) != 33 {
		goto w
	}
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(q) != 7 {
		f = q
		l = t
		goto l
	}
	if base.I32_trunc_sat_f64_u(t) == 0 {
		f = q
		l = t
		goto l
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	H = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = H
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	Fn9293(m, b+448, b+176, b+160)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	f = aE
	l = bc
l:
	P = base.I32_wrap_i64(f)
	if P != 5 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = l
m:
	I = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = J
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	Fn8775(m, l0, b+128, b+112)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = j
	if O&-129 == 67 {
		ah = *(*int64)(unsafe.Add(a, uint32(b)+472))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = ah
		ai = *(*int64)(unsafe.Add(a, uint32(b)+464))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = ai
		goto i
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	Fn9072(m, b+448, b+320)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto i
r:
	am = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	Fn8938(m, b+464, b+304)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto s
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
t:
	if E == 0 {
		goto k
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	a0 = Fn10003(m, b+256)
	a = m.M
	if a0 == 0 {
		goto k
	}
	goto j
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
u:
	Fn9435(m, b+464, base.I32_wrap_i64(h))
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto v
w:
	if c == 0 {
		goto d
	}
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = base.I32_trunc_sat_f64_u(n)
	if Q == base.I32_trunc_sat_f64_u(k) {
		goto d
	}
	if base.B2i32(c == 7)&base.B2i32(Q == 0) != 0 {
		goto d
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	Fn9316(m, b+368, b+224, b+208)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(K+-1) {
		goto z
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+368))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) != 1 {
		h = c
		k = n
		goto c
	}
n:
	goto y
x:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = l
	if P&-129 == 67 {
		aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = aF
		aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = aG
		goto m
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	Fn9072(m, b+448, b+144)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto m
z:
	if K == 0 {
		h = c
		k = n
		goto c
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	a7 = Fn10003(m, b+192)
	a = m.M
	if a7 == 0 {
		h = c
		k = n
		goto c
	}
	goto n
	goto n
}
func Fn9731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var E, b, F, G, H, I, J, l, d, K, n, h, L, N, O, P int32
	var Q, R, S, o, i, T, U, V int32
	var c, p, q, W, X, Y, Z, aa, ab, r, ac, ad, ae, af, e, s int64
	var t, ag, ah, u, v, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, w, x, y, z, ay, az, aA, aB, f, g, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, j, k, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, a3, A, B, C, D float64
	E = m.G0
	b = E - 2768
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+688)) < 131073 {
		goto h
	}
	Fn8678(m, b+688)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	c = 0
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
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = p
	q = 4698054649654018048
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = q
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = q
	Fn9730(m, b+672, b+480, b+464)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	Fn9672(m, b+2752, b+448)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ab
	J = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if J != 0 {
		goto e
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(a2) != 0 {
		goto e
	}
	r = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if r != 0 {
		goto j
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	l = base.I32_trunc_sat_f64_u(a3)
	if l != 0 {
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ad
	if l != 0 {
		d = l4
		goto i
	}
	d = 35129136
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	s = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	t = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = t
	ag = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	Fn9870(m, b+624, b+144, b+128, b+112)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = *(*float64)(unsafe.Add(a, uint32(b)+672))
	v = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if v != 1 {
		goto k
	}
	if u != 1 {
		goto b
	}
	if base.F64_eq(B, A) != 0 {
		goto f
	}
b:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn9813(m, l0, b+32, b+16, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
g:
	m.G0 = b + 2768
	return
a:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto g
e:
	aw = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ax
	Fn9120(m, b+640, 2)
	a = m.M
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = w
	x = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	z = 4698059563096604672
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	Fn9303(m, b+544, b+432, b+416, 132808088)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aB
	Fn9306(m, b+2752, b+400, b+384)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = 4698059563096604672
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	g = 6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	aC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	Fn9724(m, b+608, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aL
	Fn8808(m, b+592, b+288, b+272)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = aM
	j = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = k
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aN
	C = *(*float64)(unsafe.Add(a, uint32(l3)))
	D = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if j != 1 {
		goto l
	}
	if k != 1 {
		goto c
	}
	if base.F64_eq(D, C) != 0 {
		goto d
	}
c:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	Fn9813(m, l0, b+192, b+176, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto g
j:
	if r&4294967167 != 67 {
		goto e
	}
	ae = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = af
	d = l4
	goto i
k:
	n = base.I32_wrap_i64(u)
	h = base.I32_wrap_i64(v)
	if h&-129 != 67 {
		goto m
	}
	if n&-129 == 67 {
		goto n
	}
m:
	if h != n {
		goto b
	}
	if h != 4 {
		goto o
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	L = Fn10146(m, b+96, b+80)
	a = m.M
	if L == 0 {
		goto f
	}
	goto b
o:
	if base.I32_trunc_sat_f64_u(B) == base.I32_trunc_sat_f64_u(A) {
		goto f
	}
	goto b
n:
	am = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	N = Fn10130(m, b+64, b+48)
	a = m.M
	if N == 0 {
		goto b
	}
	goto f
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto g
l:
	o = base.I32_wrap_i64(k)
	i = base.I32_wrap_i64(j)
	if i&-129 != 67 {
		goto p
	}
	if o&-129 == 67 {
		goto q
	}
p:
	if i != o {
		goto c
	}
	if i != 4 {
		goto r
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	T = Fn10146(m, b+256, b+240)
	a = m.M
	if T == 0 {
		goto d
	}
	goto c
r:
	if base.I32_trunc_sat_f64_u(D) == base.I32_trunc_sat_f64_u(C) {
		goto d
	}
	goto c
q:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aV
	U = Fn10130(m, b+224, b+208)
	a = m.M
	if U == 0 {
		goto c
	}
	goto d
	goto d
}
