package p260

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p259"
	"math"
	"unsafe"
)

func Fn179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, Z, aa, s, c, e, ab, f, n, ac, t, u, v, ad, ae int32
	var w, g, af, h, o, ag, x, y, z, ah, ai, aj, ak, A, i, al int32
	var j, p, am, B, C, D, an, ao, ap, E, k, aq, l, q, ar, F int32
	var G, H, as, at, r, au, av, aw, ax int32
	var d, ay, az, aA, aB, aC, aD, I, J, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, K, L, N, aM, aN, aO, aP, aQ, aR, O, P, aS, aT, aU, aV int64
	var aW, aX, Q, aY, aZ, a0, a1, a2, a3, a4, a5, R, a6, a7, S, a8 int64
	var a9, T, ba, bb, U, bc, bd, be, bf, bg, bh, bi, bj, V int64
	var bk, bl, bm, bn, W, X, bo, bp, bq, br, bs, bt float64
	Y = m.G0
	b = Y - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+464)) < 131073 {
		goto e
	}
	Fn8678(m, b+464)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = az
	s = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*float64)(unsafe.Add(a, uint32(l2)))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aA == 7 {
		goto k
	}
	e = s
l:
	if e == 0 {
		f = s
		goto m
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ab
m:
	if f == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(n)>>16) != f {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	t = c + ac
	u = n & 65535
	v = u << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	bl = *(*float64)(unsafe.Add(a, uint32(t+v+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bl
n:
	I = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	Fn9870(m, b+448, b+288, b+272, b+256)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	w = 0
	bm = *(*float64)(unsafe.Add(a, uint32(l2)))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aI == 7 {
		goto o
	}
	g = w
p:
	if g == 0 {
		h = w
		goto q
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = af
q:
	if h == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[3])))
	if int32(uint32(o)>>16) != h {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	x = c + ag
	y = o & 65535
	z = y << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aJ
	bn = *(*float64)(unsafe.Add(a, uint32(x+z+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bn
r:
	K = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	Fn10157(m, b+416, b+224, 444368, 3907104)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(N+-1) {
		goto s
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+416))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto b
	}
h:
	E = 0
	br = *(*float64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aY == 7 {
		goto t
	}
	k = E
u:
	if k == 0 {
		l = E
		goto v
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aq
v:
	if l == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[4])))
	if int32(uint32(q)>>16) != l {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	F = c + ar
	G = q & 65535
	H = G << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aZ
	bs = *(*float64)(unsafe.Add(a, uint32(F+H+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bs
w:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	Fn10157(m, b+400, b+112, 3152, 3907320)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if r < 6 {
		goto c
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bt) == 0) != 0 {
		goto c
	}
	if r|128 == 195 {
		goto c
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	S = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9293(m, b+384, b+96, b+80)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
x:
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	ba = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	U = 4683354385349083136
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	Fn9233(m, b+368, b+64, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	Fn9870(m, b+352, b+32, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ax == 0 {
		goto y
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
d:
	m.G0 = b + 2512
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(bk)
	goto l
f:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
	Fn9162(m, b+352, b+304, 447672, 3906960)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(bm)
	goto p
g:
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	Fn9162(m, b+352, b+240, 444352, 3907032)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto r
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if ak != 0 {
		goto z
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.I32_trunc_sat_f64_u(bo) == 0 {
		goto h
	}
z:
	A = 0
	bp = *(*float64)(unsafe.Add(a, uint32(l2)))
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aO == 7 {
		goto A
	}
	i = A
B:
	if i == 0 {
		j = A
		goto C
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = al
C:
	if j == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[5])))
	if int32(uint32(p)>>16) != j {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	B = c + am
	C = p & 65535
	D = C << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	bq = *(*float64)(unsafe.Add(a, uint32(B+D+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bq
D:
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aS
	Fn9870(m, b+352, b+176, b+160, b+144)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto E
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	goto d
s:
	if N == 0 {
		goto b
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aj = Fn10003(m, b+208)
	a = m.M
	if aj != 0 {
		goto h
	}
	goto b
A:
	i = base.I32_trunc_sat_f64_u(bp)
	goto B
j:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	Fn9162(m, b+352, b+192, 444072, 3907176)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto D
E:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto d
t:
	k = base.I32_trunc_sat_f64_u(br)
	goto u
i:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	Fn9162(m, b+352, b+128, 444072, 3907248)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto w
c:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a9
	goto x
y:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto d
}
func Fn304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var w, b, x, y, z, A, B, e, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U int32
	var c, V, W, h, X, Y, Z, i, aa, ab, ac, ad, j, k, ae, af int64
	var ag, l, ah, ai, aj, ak, f, al, am, an, ao, ap, aq, n, ar, as int64
	var o, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, p, q, d, r int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, s int64
	var a8, t, u, a9, ba, g, v, bb float64
	w = m.G0
	b = w - 2640
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+576)) < 131073 {
		goto c
	}
	Fn8678(m, b+576)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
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
	z = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if z != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
i:
	A = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if A != 0 {
		goto j
	}
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l7))) = W
j:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	e = B + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	a8 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	X = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	Fn9886(m, b+416, b+256, b+240)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(i+-1) {
		goto k
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+416))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto d
	}
e:
	k = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	a9 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	ae = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	Fn9887(m, b+2624, b+208, b+192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn305(m, b+544, float64(1), float64(2))
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if l == 0 {
		goto l
	}
	if l != 7 {
		goto f
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(ba) != 0 {
		goto f
	}
l:
	Fn10017(m, 42, 96968)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 2640
	return
d:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto m
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto b
k:
	if i == 0 {
		goto e
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	D = Fn10003(m, b+224)
	a = m.M
	if D == 0 {
		goto e
	}
	goto d
m:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto b
f:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	Fn10157(m, b+2624, b+176, 97080, 2622480)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	g = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	f = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	Fn10157(m, b+560, b+160, 97096, 2622552)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = g
	if 1 < uint64(f+-1) {
		goto n
	}
	v = float64(0)
	if base.F64_gt(g, v)|base.F64_lt(g, v) == 1 {
		goto g
	}
h:
	ar = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	Fn10157(m, b+2624, b+128, 97312, 2622624)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bb
	o = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	at = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	Fn10157(m, b+512, b+112, 97328, 2622696)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if au&4294967167 != 67 {
		goto o
	}
	av = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aw
p:
	az = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aB&4294967167 != 67 {
		goto q
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aD
r:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aI&4294967167 != 67 {
		goto s
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aK
t:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if aP&4294967167 != 67 {
		goto u
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aR
v:
	p = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = q
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	aU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4681425292198150144
	aW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 4681425841953964032
	aY = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4681429140488847360
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	Fn10143(m, b+432, 9, b+272)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn9870(m, b+2624, b+32, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto w
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto b
g:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto x
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto b
n:
	if f == 0 {
		goto h
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	K = Fn10003(m, b+144)
	a = m.M
	if K == 0 {
		goto h
	}
	goto g
x:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto b
o:
	ax = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	Fn9072(m, b+2624, b+96)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto p
q:
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	Fn9072(m, b+2624, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto r
s:
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	Fn9072(m, b+2624, b+64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto t
u:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	Fn9072(m, b+2624, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto v
w:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto b
}
func Fn329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, i, r, g, j, R, d, t, S, T, U, V, W int32
	var X, Y, Z, aa, f, ab, k, ac, ad, u, ae, af, ag, h, l, ah int32
	var e, v, ai, aj, ak, al, am, an, n, ao, ap, aq, ar, as int32
	var c, w, at, au, av, aw, ax, x, ay, az, aA, aB, aC, aD, aE, aF int64
	var y, z, aG, aH, aI, aJ, aK, aL, aM, aN, aO, o, aP, aQ, aR, aS int64
	var aT, aU, A, aV, aW, aX, p, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, B, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, C, D int64
	var E, F, bk, s, G, H, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, I, J, bx, by, bz, bA, bB, K, L, q, bC, N float64
	O = m.G0
	b = O - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(P-(b+848)) < 131073 {
		goto b
	}
	Fn8678(m, b+848)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	r = i + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	bv = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = w
	at = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = at
	g = b + 608
	j = b + 496
	R = m.G0
	d = R - 48
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t == 6 {
		goto l
	}
	if t != 33 {
		goto m
	}
	au = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = av
	Fn8721(m, d+32, d+16)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = ax
	Fn8779(m, g, d)
	a = m.M
c:
	m.G0 = d + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(x+-1) {
		goto n
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+608))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 243456)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*float64)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(bw))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(U)>>4) & 1)
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto c
d:
	Fn9120(m, b+800, 4)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aB
	Fn10157(m, b+784, b+464, 376, 5476416)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aF
	Fn9306(m, b+592, b+448, b+432)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = -2251799813685248
	y = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	aG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	Fn9895(m, b+832, b+416, b+400, b+384, 0, b+584)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	Fn10157(m, b+816, b+368, 639584, 5476488)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(l1)
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	f = i + aa
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aM
	bx = *(*float64)(unsafe.Add(a, uint32(f)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bx
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aN
	by = *(*float64)(unsafe.Add(a, uint32(f)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = by
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aO
	bz = *(*float64)(unsafe.Add(a, uint32(f)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bz
	Fn9120(m, b+720, 2)
	a = m.M
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	aP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aU
	Fn9876(m, b+704, b+352, b+336, b+320, b+304)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn9120(m, b+688, 2)
	a = m.M
	bA = *(*float64)(unsafe.Add(a, uint32(b)+688))
	k = i + base.I32_trunc_sat_f64_u(bA)
	ac = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4693351213788299264
	ad = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ad)
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	if u != 0 {
		goto o
	}
	ae = Fn10115(m, 721008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+552)) = base.F64_convert_i32_u(ae)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	Fn9394(m, b+592, b+288, 2475384, b+272)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
p:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	aY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	Fn9876(m, b+672, b+256, b+240, b+224, b+208)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	h = b + 520
	l = b + 192
	ah = m.G0
	e = ah - 48
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if v == 6 {
		goto q
	}
	if v != 33 {
		goto r
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a7
	Fn8721(m, e+32, e+16)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = a9
	Fn8779(m, h, e)
	a = m.M
f:
	m.G0 = e + 48
	B = *(*int64)(unsafe.Add(a, uint32(b)+528))
	if 1 < uint64(B+-1) {
		goto s
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+520))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 243456)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if x == 0 {
		goto e
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	V = Fn10003(m, b+480)
	a = m.M
	if V == 0 {
		goto e
	}
	goto d
o:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(u)
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*float64)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+base.I32_trunc_sat_f64_u(bB))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(ak)>>4) & 1)
	goto f
r:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto f
g:
	Fn9120(m, b+656, 2)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	Fn10157(m, b+640, b+160, 376, 5476560)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	Fn9306(m, b+592, b+144, b+128)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	n = b + 112
	C = *(*int64)(unsafe.Add(a, uint32(n)+8))
	D = C + -1
	if 3 < uint64(D) {
		goto i
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto t
	}
	E = *(*int64)(unsafe.Add(a, uint32(n)))
	if 18444492273895866367 < uint64(E) {
		goto u
	}
	F = E
v:
	s = F
j:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = s
	G = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn9895(m, b+624, b+96, b+80, b+64, 1, b+512)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	Fn9870(m, b+592, b+48, b+32, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	Fn10015(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if B == 0 {
		goto h
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	al = Fn10003(m, b+176)
	a = m.M
	if al == 0 {
		goto h
	}
	goto g
k:
	s = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(N)) | -2251799813685248
	goto j
i:
	bC = *(*float64)(unsafe.Add(a, uint32(n)))
	N = bC
	goto k
t:
	q = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_ge(q, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		N = q
		goto k
	}
w:
	bk = Fn9997(m, q)
	a = m.M
	s = bk
	goto j
u:
	F = 9221120237041090560
	goto v
}
func Fn438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, e, c, d, N, k, O, P, Q, l, R, f, S int32
	var T, U, n, V, W, X, Y, o, Z, aa, ab, ac, p, ad, ae, af int32
	var ag, ah, ai, aj int32
	var q, r, s, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, t, g, u, v, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, w int64
	var h, x, y, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, z, i, A int64
	var B, aS, aT, aU, aV, aW, aX, aY, aZ, C, D, E, j, F, G, a0 int64
	var a1, a2, a3, a4, a5, a6, H, a7, a8, a9, ba, I int64
	var bb, bc, bd, be, bf, bg, bh float64
	J = m.G0
	b = J - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+720)) < 131073 {
		goto b
	}
	Fn8678(m, b+720)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = q
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = e + c
	bb = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bb
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	k = e + N
	bc = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bc
	s = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	Fn10157(m, b+688, b+496, 127168, 5633376)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	Fn9876(m, b+672, b+480, b+464, b+448, b+432)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	l = e + Q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = at
	bd = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bd
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	Fn10157(m, b+672, b+416, 721928, 5633448)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ax
	f = *(*int32)(unsafe.Add(a, _consts[14]))
	S = Fn10113(m, f+6371, c)
	a = m.M
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	u = 4691882197534113792
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(S)
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	aC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
	Fn9933(m, b+672, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	n = e + U
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aD
	be = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = be
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	Fn10157(m, b+672, b+320, 721928, 5633736)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aH
	W = Fn10113(m, f+6372, c)
	a = m.M
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = w
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h
	x = 4694607543261986816
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(W)
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	aI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	aM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	Fn9933(m, b+672, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	o = e + Y
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aN
	bf = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bf
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	Fn10157(m, b+672, b+224, 721928, 5634024)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aR
	aa = Fn10113(m, f+6373, c)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	A = 4694607680700940288
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	aW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	Fn9933(m, b+672, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	p = e + ac
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aX
	bg = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bg
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	Fn10157(m, b+544, b+128, 721928, 5634312)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = C
	ae = Fn10113(m, f+6374, c)
	a = m.M
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	F = 4694723747897147392
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(ae)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	Fn9933(m, b+544, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	Fn10157(m, b+544, b+32, 721928, 5634600)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = H
	bh = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bh
	ah = Fn10113(m, f+6375, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ah)
	if base.I32_wrap_i64(H) != 0 {
		goto d
	}
	Fn10017(m, 42, 96824)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	Fn9166(m, b+672, b+16, 244040, b, 5635896, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2768
	return
}
func Fn636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, i, r, g, j, R, d, t, S, T, U, V, W int32
	var X, Y, Z, aa, f, ab, k, ac, ad, u, ae, af, ag, h, l, ah int32
	var e, v, ai, aj, ak, al, am, an, n, ao, ap, aq, ar, as int32
	var c, w, at, au, av, aw, ax, x, ay, az, aA, aB, aC, aD, aE, aF int64
	var y, z, aG, aH, aI, aJ, aK, aL, aM, aN, aO, o, aP, aQ, aR, aS int64
	var aT, aU, A, aV, aW, aX, p, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, B, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, C, D int64
	var E, F, bk, s, G, H, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, I, J, bx, by, bz, bA, bB, K, L, q, bC, N float64
	O = m.G0
	b = O - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(P-(b+848)) < 131073 {
		goto b
	}
	Fn8678(m, b+848)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	r = i + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	bv = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = w
	at = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = at
	g = b + 608
	j = b + 496
	R = m.G0
	d = R - 48
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t == 6 {
		goto l
	}
	if t != 33 {
		goto m
	}
	au = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = av
	Fn8721(m, d+32, d+16)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = ax
	Fn8779(m, g, d)
	a = m.M
c:
	m.G0 = d + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(x+-1) {
		goto n
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+608))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 243456)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*float64)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(bw))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(U)>>4) & 1)
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto c
d:
	Fn9120(m, b+800, 4)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aB
	Fn10157(m, b+784, b+464, 376, 5476848)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aF
	Fn9306(m, b+592, b+448, b+432)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = -2251799813685248
	y = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	aG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	Fn9895(m, b+832, b+416, b+400, b+384, 0, b+584)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	Fn10157(m, b+816, b+368, 639584, 5476920)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(l1)
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	f = i + aa
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aM
	bx = *(*float64)(unsafe.Add(a, uint32(f)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bx
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aN
	by = *(*float64)(unsafe.Add(a, uint32(f)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = by
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aO
	bz = *(*float64)(unsafe.Add(a, uint32(f)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bz
	Fn9120(m, b+720, 2)
	a = m.M
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	aP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aU
	Fn9876(m, b+704, b+352, b+336, b+320, b+304)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn9120(m, b+688, 2)
	a = m.M
	bA = *(*float64)(unsafe.Add(a, uint32(b)+688))
	k = i + base.I32_trunc_sat_f64_u(bA)
	ac = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4692559359257870336
	ad = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ad)
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	if u != 0 {
		goto o
	}
	ae = Fn10115(m, 721032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+552)) = base.F64_convert_i32_u(ae)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	Fn9394(m, b+592, b+288, 2475456, b+272)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
p:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	aY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	Fn9876(m, b+672, b+256, b+240, b+224, b+208)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	h = b + 520
	l = b + 192
	ah = m.G0
	e = ah - 48
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if v == 6 {
		goto q
	}
	if v != 33 {
		goto r
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a7
	Fn8721(m, e+32, e+16)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = a9
	Fn8779(m, h, e)
	a = m.M
f:
	m.G0 = e + 48
	B = *(*int64)(unsafe.Add(a, uint32(b)+528))
	if 1 < uint64(B+-1) {
		goto s
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+520))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 243456)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if x == 0 {
		goto e
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	V = Fn10003(m, b+480)
	a = m.M
	if V == 0 {
		goto e
	}
	goto d
o:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(u)
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*float64)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+base.I32_trunc_sat_f64_u(bB))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(ak)>>4) & 1)
	goto f
r:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto f
g:
	Fn9120(m, b+656, 2)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	Fn10157(m, b+640, b+160, 376, 5476992)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	Fn9306(m, b+592, b+144, b+128)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	n = b + 112
	C = *(*int64)(unsafe.Add(a, uint32(n)+8))
	D = C + -1
	if 3 < uint64(D) {
		goto i
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto t
	}
	E = *(*int64)(unsafe.Add(a, uint32(n)))
	if 18444492273895866367 < uint64(E) {
		goto u
	}
	F = E
v:
	s = F
j:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = s
	G = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn9895(m, b+624, b+96, b+80, b+64, 1, b+512)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	Fn9870(m, b+592, b+48, b+32, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	Fn10015(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if B == 0 {
		goto h
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	al = Fn10003(m, b+176)
	a = m.M
	if al == 0 {
		goto h
	}
	goto g
k:
	s = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(N)) | -2251799813685248
	goto j
i:
	bC = *(*float64)(unsafe.Add(a, uint32(n)))
	N = bC
	goto k
t:
	q = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_ge(q, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		N = q
		goto k
	}
w:
	bk = Fn9997(m, q)
	a = m.M
	s = bk
	goto j
u:
	F = 9221120237041090560
	goto v
}
func Fn873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, e, c, d, N, k, O, P, Q, l, R, f, S int32
	var T, U, n, V, W, X, Y, o, Z, aa, ab, ac, p, ad, ae, af int32
	var ag, ah, ai, aj int32
	var q, r, s, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, t, g, u, v, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, w int64
	var h, x, y, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, z, i, A int64
	var B, aS, aT, aU, aV, aW, aX, aY, aZ, C, D, E, j, F, G, a0 int64
	var a1, a2, a3, a4, a5, a6, H, a7, a8, a9, ba, I int64
	var bb, bc, bd, be, bf, bg, bh float64
	J = m.G0
	b = J - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+720)) < 131073 {
		goto b
	}
	Fn8678(m, b+720)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = q
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = e + c
	bb = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bb
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	k = e + N
	bc = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bc
	s = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	Fn10157(m, b+688, b+496, 127168, 5635968)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	Fn9876(m, b+672, b+480, b+464, b+448, b+432)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	l = e + Q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = at
	bd = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bd
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	Fn10157(m, b+672, b+416, 721928, 5636040)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ax
	f = *(*int32)(unsafe.Add(a, _consts[14]))
	S = Fn10113(m, f+6380, c)
	a = m.M
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	u = 4691882197534113792
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(S)
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	aC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
	Fn9933(m, b+672, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	n = e + U
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aD
	be = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = be
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	Fn10157(m, b+672, b+320, 721928, 5636328)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aH
	W = Fn10113(m, f+6381, c)
	a = m.M
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = w
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h
	x = 4694607543261986816
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(W)
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	aI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	aM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	Fn9933(m, b+672, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	o = e + Y
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aN
	bf = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bf
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	Fn10157(m, b+672, b+224, 721928, 5636616)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aR
	aa = Fn10113(m, f+6382, c)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	A = 4694607680700940288
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	aW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	Fn9933(m, b+672, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	p = e + ac
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aX
	bg = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bg
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	Fn10157(m, b+544, b+128, 721928, 5636904)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = C
	ae = Fn10113(m, f+6383, c)
	a = m.M
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	F = 4694723747897147392
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(ae)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	Fn9933(m, b+544, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	Fn10157(m, b+544, b+32, 721928, 5637192)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = H
	bh = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bh
	ah = Fn10113(m, f+6384, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ah)
	if base.I32_wrap_i64(H) != 0 {
		goto d
	}
	Fn10017(m, 42, 96824)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	Fn9166(m, b+672, b+16, 244040, b, 5638920, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2768
	return
}
func Fn2080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var q, c, e, ai, f, j, aj, r, s, t, ak, al, am, u, g, an int32
	var h, k, ao, v, w, x, ap, aq, y, ar, as int32
	var d, at, au, av, aw, z, ax, ay, A, B, az, aA, aB, aC, C, aD int64
	var aE, aF, aG, l, aH, aI, aJ, n, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, o, p, D, i, E, aT, aU, F, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, G, H, I, a3, a4, a5, a6, a7, a8, a9, ba, bb, J int64
	var bc, K, L, N, O, bd, P, Q, be, bf, R, S, bg, bh, bi float64
	T = m.G0
	b = T - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(U-(b+528)) < 131073 {
		goto e
	}
	Fn8678(m, b+528)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	d = 0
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
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = au
	Fn10157(m, b+512, b+336, 135176, 3606000)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if X != 72 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*float64)(unsafe.Add(a, uint32(b)+512))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(bc))))
	L = base.F64_convert_i32_u(Z)
l:
	if base.F64_eq(L, float64(1)) != 0 {
		goto f
	}
b:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2576
	return
a:
	return
f:
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	Fn10157(m, b+496, b+304, 135176, 3606072)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	az = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	Fn9878(m, b+480, b+288, b+272)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	Fn10157(m, b+464, b+256, 177168, 3606144)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(C+-1) {
		goto m
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+464))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) != 1 {
		goto d
	}
	goto b
n:
	if base.I32_wrap_i64(z) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(K) != 1 {
		goto b
	}
	goto f
k:
	av = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	Fn9872(m, b+416, b+320)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+416))
	z = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if z != 1 {
		goto n
	}
	L = K
	goto l
d:
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	Fn10157(m, b+416, b+224, 207456, 3606216)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	aH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	if l == 0 {
		goto c
	}
	if l != 7 {
		goto o
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(bd) == 0 {
		goto c
	}
o:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	Fn10157(m, b+416, b+208, 292112, 3606288)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n
	aK = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aK
	if 1 < uint64(n+-1) {
		goto p
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+480))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) != 1 {
		goto c
	}
	goto b
m:
	if C == 0 {
		goto d
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	ae = Fn10003(m, b+240)
	a = m.M
	if ae != 0 {
		goto b
	}
	goto d
c:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	be = *(*float64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aP == 7 {
		goto q
	}
	e = q
r:
	if e == 0 {
		f = q
		goto s
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ai
s:
	if f == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[16])))
	if int32(uint32(j)>>16) != f {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	r = c + aj
	s = j & 65535
	t = s << 3
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aQ
	bf = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bf
t:
	o = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	D = 4687665020685778944
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = D
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	E = 4689030064371662848
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	Fn9876(m, b+384, b+160, b+144, b+128, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(F+-1) {
		goto u
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+384))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto h
	}
	goto b
p:
	if n == 0 {
		goto c
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	ah = Fn10003(m, b+192)
	a = m.M
	if ah != 0 {
		goto b
	}
	goto c
q:
	e = base.I32_trunc_sat_f64_u(be)
	goto r
g:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	Fn9162(m, b+416, b+176, 244760, 3606360)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto t
h:
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aY
	u = 0
	bg = *(*float64)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 7 {
		goto v
	}
	g = u
w:
	if g == 0 {
		h = u
		goto x
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = an
x:
	if h == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[17])))
	if int32(uint32(k)>>16) != h {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	v = c + ao
	w = k & 65535
	x = w << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a0
	bh = *(*float64)(unsafe.Add(a, uint32(v+x+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bh
j:
	G = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	aq = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	y = c + aq
	bi = *(*float64)(unsafe.Add(a, uint32(y)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bi
	I = int64(*(*uint8)(unsafe.Add(a, uint32(y)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	Fn10157(m, b+432, b+64, 302680, 3606504)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	Fn9876(m, b+416, b+48, b+32, b+16, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
u:
	if F == 0 {
		goto b
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	am = Fn10003(m, b+96)
	a = m.M
	if am == 0 {
		goto b
	}
	goto h
v:
	g = base.I32_trunc_sat_f64_u(bg)
	goto w
i:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	Fn9162(m, b+416, b+80, 245448, 3606432)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn2471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, b, E, F, G, j, e, f, H, g, h, I, k, l, n, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W int32
	var c, i, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, o, p, ai int64
	var aj, ak, q, al, am, an, ao, ap, aq, ar, as, r, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, s, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, t, aX, aY, u, v int64
	var w, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, x, y int64
	var z, A, bc, bd, d, be, B, C float64
	D = m.G0
	b = D - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(E-(b+624)) < 131073 {
		goto c
	}
	Fn8678(m, b+624)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = X
	if 1 < uint64(i+-1) {
		goto h
	}
	z = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto b
	}
d:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l4))) = ad
	j = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*float64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ae == 7 {
		goto i
	}
	f = j
j:
	if f == 0 {
		g = j
		goto k
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = H
k:
	if g == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[18])))
	if int32(uint32(h)>>16) != g {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	k = e + I
	l = h & 65535
	n = l << 3
	af = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = af
	bd = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bd
l:
	o = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	d = float64(0)
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if K != 7 {
		goto n
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(be) == 0 {
		goto o
	}
n:
	if ai != 6 {
		goto p
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	Fn8778(m, b+432, b+256)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(q+-1) {
		goto q
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+432))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto f
	}
g:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	Fn10157(m, b+448, b+96, 3152, 4356672)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = d
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	Fn9933(m, b+448, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a7
r:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a9
s:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	Fn10157(m, b+448, b, 5336, 4356744)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		x = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
		y = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(b)+608)) = y
		*(*int64)(unsafe.Add(a, uint32(b)+592)) = y
		*(*int64)(unsafe.Add(a, uint32(b)+600)) = x
		d = base.F64_add(d, float64(1))
		goto m
	}
a:
	return
b:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ab
	goto d
h:
	if i == 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Z
	G = Fn10003(m, b+416)
	a = m.M
	if G != 0 {
		goto d
	}
	goto b
i:
	f = base.I32_trunc_sat_f64_u(bc)
	goto j
e:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	Fn9162(m, b+448, b+400, 487888, 4356456)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto l
o:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T == 0 {
		goto t
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
u:
	m.G0 = b + 2672
	return
p:
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aH
	Fn10157(m, b+496, b+384, 96720, 6245160)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	Fn10157(m, b+480, b+368, 3152, 6245232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = d
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aP
	aR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	aS = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aU
	Fn9924(m, b+608, b+352, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto s
f:
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	Fn10157(m, b+560, b+224, 96720, 4356528)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	Fn10157(m, b+528, b+208, 3152, 4356600)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = d
	at = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	az = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	aA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	aB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	Fn9924(m, b+576, b+192, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto r
q:
	if q == 0 {
		goto g
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	L = Fn10003(m, b+240)
	a = m.M
	if L == 0 {
		goto g
	}
	goto f
t:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto u
}
func Fn2578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, b, x, y, z, A, i, B, C, D, E, j, F, k, G, H int32
	var I, J, d, f, l, K, L, N, O, P, Q, n, R, S, e, g int32
	var T, U int32
	var c, o, V, W, X, Y, Z, aa, ab, ac, h, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, p, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, q, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var r, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var s, t, bh, u, v float64
	w = m.G0
	b = w - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+672)) < 131073 {
		goto e
	}
	Fn8678(m, b+672)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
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
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(o+-1) {
		goto j
	}
	s = *(*float64)(unsafe.Add(a, uint32(l4)))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) != 1 {
		goto c
	}
k:
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if h == 0 {
		goto l
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l4)))
	i = base.I32_trunc_sat_f64_u(bh)
	if h != 7 {
		goto f
	}
	if i != 0 {
		goto f
	}
l:
	Fn10017(m, 42, 97192)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 2720
	return
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
j:
	if o == 0 {
		goto c
	}
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = W
	z = Fn10003(m, b+528)
	a = m.M
	if z != 0 {
		goto k
	}
	goto c
m:
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto b
f:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[14]))
	E = Fn10113(m, D+5903, C)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(E)
	j = base.I32_wrap_i64(h)
	if j == 81 {
		goto n
	}
	if j != 72 {
		goto o
	}
	F = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(k+i)+12))
	if G == F {
		goto p
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	Fn10157(m, b+608, b+304, 221528, 5512128)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	Fn9876(m, b+624, b+288, b+272, b+256, b+240)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
q:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = az
g:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U == 0 {
		goto r
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
h:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ba
	goto g
d:
	n = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	S = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	e = Fn10049(m, S, 72)
	a = m.M
	g = R + e
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	aY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	Fn10109(m, e, n, b+400)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	Fn10109(m, e, 1, b+384)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(e)
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a2
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	Fn8959(m, b+624, b+368, b+352, b+336, b+320)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto h
o:
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	Fn10157(m, b+592, b+128, 221528, 6293040)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	Fn9876(m, b+640, b+112, b+96, b+80, b+64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
n:
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aB
	Fn8778(m, b+560, b+512)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(q+-1) {
		goto s
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+560))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto i
	}
	goto d
p:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	d = Fn10049(m, J, 72)
	a = m.M
	f = k + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	l = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	Fn10109(m, d, l, b+224)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	Fn10109(m, d, 1, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(d)
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	at = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	ax = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	Fn9194(m, b+624, b+192, b+176, b+160, b+144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto q
i:
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aF
	Fn10157(m, b+608, b+480, 221528, 5512200)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aI
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aN
	Fn9876(m, b+624, b+464, b+448, b+432, b+416)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
s:
	if q == 0 {
		goto d
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aD
	L = Fn10003(m, b+496)
	a = m.M
	if L == 0 {
		goto d
	}
	goto i
r:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto b
}
func Fn2786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, T, U, V, W, X, l, j, Y, g, t, Z, q, u, r int32
	var v, aa, ab, ac, i, ad, ae, h, af, ag, ah, w, ai, x, d, aj int32
	var y, ak, al, am, an, z, ao, A, e, ap, B, aq, ar, as, n, o int32
	var C, D, at, au, av, s, E, aw, F, f, ax, G, ay, az, aA int32
	var c, aB, aC, aD, aE, aF, aG, H, k, aH, aI, aJ, I, aK, aL, J int64
	var aM, aN, aO, aP, aQ, aR, aS, K, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, L, a5, a6, a7, a8, a9, N, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, O, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var P, Q, p, R, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF float64
	var bG float64
	_ = Z
	S = m.G0
	b = S - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(T-(b+576)) < 131073 {
		goto d
	}
	Fn8678(m, b+576)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aC
	Fn10157(m, b+496, b+368, 3152, 5632800)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if W != 1 {
		goto g
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aE
	Fn10157(m, b+560, b+352, 3152, 5632872)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aG
	l = b + 496
	j = b + 336
	Y = m.G0
	g = Y - 32
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	H = int64(*(*uint32)(unsafe.Add(a, uint32(j)+8)))
	if H == 1 {
		goto h
	}
	P = float64(0)
i:
	*(*float64)(unsafe.Add(a, uint32(l))) = P
	if H != 1 {
		goto j
	}
	Q = *(*float64)(unsafe.Add(a, uint32(j)))
	k = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = k
	aH = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aJ
	t = Fn10151(m, g+16, g)
	a = m.M
	if t != 2 {
		i = t
		goto b
	}
	Z = base.B2i32(base.I32_wrap_i64(k) == 2)
	if base.I32_wrap_i64(k) == 2 {
		goto k
	}
	p = Q
l:
	if base.I32_wrap_i64(k) == 2 {
		goto m
	}
	I = k
n:
	q = base.I32_wrap_i64(I)
	u = q & -129
	if u != 67 {
		goto e
	}
	if q != 1 {
		goto e
	}
	if base.F64_eq(p, float64(0)) != 0 {
		goto f
	}
	i = 0
b:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	if i != 0 {
		goto o
	}
	R = float64(1)
p:
	*(*float64)(unsafe.Add(a, uint32(l))) = R
j:
	m.G0 = g + 32
	bu = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_ne(bu, float64(0)) != 0 {
		goto c
	}
g:
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	Fn10157(m, b+496, b+320, 710344, 5632944)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	aM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	if base.I32_wrap_i64(J) != 72 {
		goto q
	}
	ae = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = *(*float64)(unsafe.Add(a, uint32(b)+560))
	af = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(bv))+12))
	if af == ae {
		goto r
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	Fn10157(m, b+496, b+192, 111680, 5633016)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aP
	bw = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bw
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	Fn10157(m, b+496, b+176, 3152, 5633088)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+496))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	w = h + l1
	by = *(*float64)(unsafe.Add(a, uint32(w)+8))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	x = 4
	Fn9120(m, b+480, x)
	a = m.M
	bz = *(*float64)(unsafe.Add(a, uint32(b)+480))
	d = h + base.I32_trunc_sat_f64_u(bz)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ai)
	aj = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(aj)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = by
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bx
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4694477526012002304
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 4694676056580292608
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	if y != 0 {
		goto s
	}
	ak = Fn10115(m, 757704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(ak)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	aT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV
	Fn9394(m, b+496, b+160, 2503824, b+144)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
t:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	Fn9870(m, b+496, b+128, b+112, b+96)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	m.G0 = b + 2624
	return
a:
	return
h:
	P = float64(1)
	goto i
k:
	p = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Q))
	goto l
f:
	v = base.I32_trunc_sat_f64_u(p)
	if v != 0 {
		goto u
	}
	i = 1
	goto b
e:
	r = 0
	if q != 1 {
		i = r
		goto b
	}
	if u != 67 {
		i = r
		goto b
	}
	if base.F64_ne(p, float64(0)) != 0 {
		i = r
		goto b
	}
	goto f
m:
	I = 1
	goto n
u:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+v)))
	i = base.B2i32(ac == aa)
	goto b
o:
	R = float64(0)
	goto p
q:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = be
	Fn10157(m, b+400, b+304, 111680, 6310104)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bf
	bD = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bD
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bh
	Fn10157(m, b+480, b+288, 3152, 6310176)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	E = s + l1
	bE = *(*float64)(unsafe.Add(a, uint32(E)+8))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	bF = *(*float64)(unsafe.Add(a, uint32(b)+480))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+488))
	F = 4
	Fn9120(m, b+464, F)
	a = m.M
	bG = *(*float64)(unsafe.Add(a, uint32(b)+464))
	f = s + base.I32_trunc_sat_f64_u(bG)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aw)
	ax = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(ax)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bE
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bF
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4694477526012002304
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4694676056580292608
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[21])))
	if G != 0 {
		goto v
	}
	ay = Fn10115(m, 909032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(ay)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	bj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bl
	Fn9394(m, b+400, b+272, 5633232, b+256)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
w:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = br
	Fn9870(m, b+400, b+240, b+224, b+208)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
r:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	Fn10157(m, b+544, b+80, 3152, 5633160)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	z = h + l1
	bA = *(*float64)(unsafe.Add(a, uint32(z)+8))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+544))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	A = 4
	Fn9120(m, b+512, A)
	a = m.M
	bC = *(*float64)(unsafe.Add(a, uint32(b)+512))
	e = h + base.I32_trunc_sat_f64_u(bC)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ao)
	ap = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(ap)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bA
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bB
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4694477526012002304
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 4694676056580292608
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	if B != 0 {
		goto x
	}
	aq = Fn10115(m, 757752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(aq)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	Fn9394(m, b+496, b+64, 2503896, b+48)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
y:
	as = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	n = Fn10049(m, as, 72)
	a = m.M
	o = h + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	C = 16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + C
	D = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	Fn10109(m, n, D, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(n)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	ba = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	Fn9301(m, b+496, b+C, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
s:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(y)
	goto t
x:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(B)
	goto y
v:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(G)
	goto w
}
func Fn2801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var P, b, Q, R, d, k, i, q, S, j, T, r, U, V, s, e int32
	var t, W, X, Y, u, f, v, Z, aa, ab, l, n, w, ac, ad, x int32
	var g, y, ae, af, ag, ah, ai, aj, ak int32
	var c, p, al, z, A, h, B, C, am, an, ao, D, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, E, az, aA, aB, aC, aD, F, aE, aF, aG int64
	var G, H, aH, aI, aJ, aK, I, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var J, K, L, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var N, o, O, a3, a4, a5, a6, a7, a8, a9 float64
	P = m.G0
	b = P - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Q-(b+656)) < 131073 {
		goto b
	}
	Fn8678(m, b+656)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	k = Fn10114(m, l1, 2)
	a = m.M
	i = d + k
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(p)
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = al
	N = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	q = base.I32_wrap_i64(p)
	if uint32(q) < 3 {
		goto d
	}
	Fn10056(m, k)
	a = m.M
d:
	z = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = z
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	Fn8869(m, b+528, b+384, b+368, b+352)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+528))
	j = *(*int32)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = o
	if uint32(j) < 3 {
		goto e
	}
	Fn10056(m, k)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	r = d + T
	C = int64(*(*uint8)(unsafe.Add(a, uint32(r)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = C
	O = *(*float64)(unsafe.Add(a, uint32(r)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = O
	if C != 72 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(O))+12))
	if U == 0 {
		goto g
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	Fn10157(m, b+528, b+240, 111680, 2700888)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ao
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a3
	s = 2
	Fn9120(m, b+576, s)
	a = m.M
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	e = d + base.I32_trunc_sat_f64_u(a4)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = o
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = N
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	if t != 0 {
		goto h
	}
	W = Fn10115(m, 128832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(W)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	ap = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	Fn9394(m, b+528, b+224, 2103936, b+208)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
i:
	as = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	Fn9870(m, b+528, b+192, b+176, b+160)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	ah = *(*int32)(unsafe.Add(a, _consts[14]))
	ai = Fn10113(m, ah+394, k)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(ai)
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	K = 4683599026686263296
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	aU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	Fn9183(m, b+528, b+64, b+48, b+32, 1044242923)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak == 0 {
		goto j
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	Fn10004(m, l0, b+16, b)
	a = m.M
k:
	m.G0 = b + 2704
	return
a:
	return
f:
	G = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	Fn10157(m, b+528, b+336, 111680, 6191520)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aH
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a7
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aJ
	x = 2
	Fn9120(m, b+544, x)
	a = m.M
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	g = d + base.I32_trunc_sat_f64_u(a8)
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = a9
	aK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = o
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	if y != 0 {
		goto l
	}
	ae = Fn10115(m, 904048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(ae)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	aL = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aN
	Fn9394(m, b+528, b+320, 2700960, b+304)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
m:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	Fn9870(m, b+528, b+288, b+272, b+256)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
g:
	a5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	u = 2
	Fn9120(m, b+608, u)
	a = m.M
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	f = d + base.I32_trunc_sat_f64_u(a6)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = o
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = a5
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	if v != 0 {
		goto n
	}
	Z = Fn10115(m, 128864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Z)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	az = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	Fn9394(m, b+528, b+144, 2104008, b+128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
o:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	l = Fn10049(m, ab, 72)
	a = m.M
	n = d + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	w = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	aC = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	Fn10109(m, l, w, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	aE = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	Fn9301(m, b+528, b+96, b+80)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(t)
	goto i
n:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(v)
	goto o
l:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(y)
	goto m
j:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	goto k
}
func Fn3209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var I, a, J, K, L, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, e, d, h, ah, ai, aj int32
	var c, i, j, ak, al, am, an, ao, ap, aq, ar, k, as, at, au, av int64
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, l, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, n, o, p, q, aS, aT, r, aU, aV int64
	var aW, aX, s, t, u, v, w, x, y, z, f, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, A int64
	var B, C, D, E, F, G, g, H float64
	I = m.G0
	a = I - 2704
	m.G0 = a
	if 33030144 <= uint32(a+640) {
		goto e
	}
	J = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(J-(a+640)) < 131073 {
		goto e
	}
	Fn8678(m, a+640)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	i = 4683934102854828032
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	ak = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = i
	Fn9900(m, a+624, a+448, a+432)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = 0
	am = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = an
	Fn10157(m, a+592, a+416, 104176, 5384760)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ar
	Fn9881(m, a+512, a+400, a+384)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+520))
	if 1 < uint64(k+-1) {
		goto j
	}
	B = *(*float64)(unsafe.Add(b, uint32(a)+512))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto f
	}
g:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aB
	Fn10157(m, a+576, a+320, 107440, 5384976)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aF
	Fn9881(m, a+496, a+304, a+288)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+504))
	if 1 < uint64(l+-1) {
		goto k
	}
	D = *(*float64)(unsafe.Add(b, uint32(a)+496))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto h
	}
c:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aP
	X = Fn10129(m, a+224, 582112, 1)
	b = m.M
	if X == 0 {
		goto b
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aR
	Fn10157(m, a+2688, a+208, 428544, 5385192)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = n
	Fn10157(m, a+2688, a+192, 104480, 5385264)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = p
	aS = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aT
	Fn9881(m, a+480, a+176, a+160)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+488))
	if 1 < uint64(r+-1) {
		goto l
	}
	F = *(*float64)(unsafe.Add(b, uint32(a)+480))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto i
	}
b:
	A = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(b, uint32(l0))) = A
	m.G0 = a + 2704
	return
a:
	return
f:
	au = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = av
	Fn10157(m, a+576, a+352, 214592, 5384832)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ax
	Fn10157(m, a+560, a+336, 368, 5384904)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = az
	goto c
j:
	if k == 0 {
		goto g
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = at
	P = Fn10003(m, a+368)
	b = m.M
	if P == 0 {
		goto g
	}
	goto f
h:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aJ
	Fn10157(m, a+560, a+256, 214592, 5385048)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aL
	Fn10157(m, a+544, a+240, 3152, 5385120)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aN
	goto c
k:
	if l == 0 {
		goto c
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aH
	U = Fn10003(m, a+272)
	b = m.M
	if U == 0 {
		goto c
	}
	goto h
i:
	aW = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aX
	Fn10157(m, a+2688, a+128, 428544, 5385336)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = t
	u = 4676594587861516288
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = s
	Fn9900(m, a+2688, a+112, a+96)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = w
	Fn10157(m, a+2688, a+80, 214592, 5385408)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = y
	Fn10157(m, a+2688, a+64, 3152, 5385480)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = f
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aY
	ag = *(*int32)(unsafe.Add(b, _consts[0]))
	e = ag + l1
	g = *(*float64)(unsafe.Add(b, uint32(e)+8))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(b, uint32(a)+2688)) = g
	H = *(*float64)(unsafe.Add(b, uint32(a)+544))
	if f != 1 {
		goto m
	}
	if d != 1 {
		goto b
	}
	if base.F64_eq(H, g) != 0 {
		goto d
	}
	goto b
l:
	if r == 0 {
		goto b
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aV
	ab = Fn10003(m, a+144)
	b = m.M
	if ab == 0 {
		goto b
	}
	goto i
d:
	aj = 2
	*(*uint8)(unsafe.Add(b, uint32(e)+32)) = uint8(aj)
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = 4607182418800017408
	goto b
m:
	h = base.I32_wrap_i64(f)
	if h&-129 != 67 {
		goto n
	}
	if d&127 == 67 {
		goto o
	}
n:
	if h != d {
		goto b
	}
	if d != 4 {
		goto p
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a2
	ah = Fn10146(m, a+48, a+32)
	b = m.M
	if ah == 0 {
		goto d
	}
	goto b
o:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a))) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = a6
	ai = Fn10130(m, a+16, a)
	b = m.M
	if ai == 0 {
		goto b
	}
	goto d
p:
	if base.I32_trunc_sat_f64_u(H) == base.I32_trunc_sat_f64_u(g) {
		goto d
	}
	goto b
	goto b
}
func Fn3382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, R, S, T, U, V, W, X, Y, Z, aa, h, ab int32
	var ac, ad, ae, af, ag, ah, i, ai, aj, ak, al, am, an, ao, ap int32
	var c, aq, j, k, l, n, ar, as, o, p, at, au, q, r, av, aw int64
	var s, t, ax, ay, u, v, az, aA, w, x, aB, aC, aD, aE, aF, aG int64
	var aH, y, aI, aJ, aK, aL, aM, z, aN, aO, aP, aQ, A, aR, aS, aT int64
	var B, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, be, bf, bg, C int64
	var D, E, f, F, g, G, d, H, e, I, bh, J, K, bi, L, N float64
	O = m.G0
	b = O - 2640
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(P-(b+576)) < 131073 {
		goto c
	}
	Fn8678(m, b+576)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	j = aq & 4294967167
	if j == 67 {
		goto k
	}
	D = float64(0)
l:
	*(*float64)(unsafe.Add(a, uint32(l0))) = D
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	if j != 67 {
		goto m
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = l
	n = 4691799871600984064
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = n
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	R = Fn10149(m, b+480, b+464)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 1 < uint32(R) {
		goto n
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = o
	p = 4691800009039937536
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = p
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	T = Fn10149(m, b+448, b+432)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 1 {
		goto d
	}
n:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = q
	r = 4691800146478891008
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = r
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	V = Fn10149(m, b+416, b+400)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if 1 < uint32(V) {
		goto o
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = s
	t = 4691800283917844480
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = t
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	X = Fn10149(m, b+384, b+368)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 1 {
		goto d
	}
o:
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = u
	v = 4658850669212467200
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = v
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	Z = Fn10149(m, b+352, b+336)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if 1 < uint32(Z) {
		goto e
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = w
	x = 4691799596723077120
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = x
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	h = Fn10149(m, b+320, b+304)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = base.B2i32(h < 1)
	if ac == 0 {
		goto e
	}
	if h < 1 {
		goto p
	}
	E = float64(0)
q:
	f = E
r:
	F = float64(0)
	if base.F64_gt(f, F)|base.F64_lt(f, F) != 0 {
		g = f
		goto s
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	ae = Fn10129(m, b+272, 210600, 1)
	a = m.M
	g = base.F64_convert_i32_s(ae)
s:
	G = float64(0)
	if base.F64_gt(g, G)|base.F64_lt(g, G) != 0 {
		d = g
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = 4688661178220544000
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	y = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = y
	if aH&4294967167 != y {
		d = float64(0)
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	af = Fn10130(m, b+256, b+240)
	a = m.M
	d = base.F64_convert_i32_s(af)
f:
	H = float64(0)
	if base.F64_gt(d, H)|base.F64_lt(d, H) != 0 {
		e = d
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = 4688661453098450944
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	z = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = z
	if aM&4294967167 != z {
		e = float64(0)
		goto g
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aQ
	ag = Fn10130(m, b+224, b+208)
	a = m.M
	e = base.F64_convert_i32_s(ag)
g:
	I = float64(0)
	if base.F64_gt(e, I)|base.F64_lt(e, I) != 0 {
		L = e
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	i = ah + l1
	bh = *(*float64)(unsafe.Add(a, uint32(i)+712))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bh
	A = int64(*(*uint8)(unsafe.Add(a, uint32(i)+720)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	Fn10157(m, b+544, b+192, 569528, 4488432)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if aj != 9 {
		goto t
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	Fn8778(m, b+496, b+112)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(B+-1) {
		goto u
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+496))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto b
	}
i:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	Fn8800(m, b+2624, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
j:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	C = bg
	N = bi
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
m:
	m.G0 = b + 2640
	return
a:
	return
k:
	D = float64(1)
	goto l
h:
	C = 2
	N = L
	goto v
d:
	L = float64(1)
	goto h
e:
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aE
	ad = Fn10129(m, b+288, 7128, 1)
	a = m.M
	f = base.F64_convert_i32_s(ad)
	goto r
p:
	E = float64(1)
	goto q
t:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a5
	Fn10157(m, b+512, b+176, 97168, 6255528)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
	Fn9870(m, b+2624, b+160, b+144, b+128)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto j
b:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	Fn10157(m, b+528, b+80, 97168, 4488504)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	Fn9870(m, b+2624, b+64, b+48, b+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto j
u:
	if B == 0 {
		goto i
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	ak = Fn10003(m, b+96)
	a = m.M
	if ak == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn3429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, b, R, S, T, U, j, y, n, c, z, V, W, A, X, Y int32
	var o, Z, aa, ab, B, ac, k, ad, ae, af, C, D, e, E, p, ag int32
	var ah, ai, F, aj, ak, al, am, an, ao, ap int32
	var l, aq, ar, G, as, at, au, av, f, aw, q, H, ax, ay, r, az int64
	var aA, s, g, I, J, aB, aC, h, aD, aE, aF, aG, aH, aI, i, aJ int64
	var t, K, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var u, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be int64
	var bf, bg, L, bh, v, w, bi, N, O, d, bj, bk, bl, bm, P, bn float64
	var x, bo float64
	Q = m.G0
	b = Q - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(R-(b+448)) < 131073 {
		goto k
	}
	Fn8678(m, b+448)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
k:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = l
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ar
	bf = *(*float64)(unsafe.Add(a, uint32(l3)))
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if G == 72 {
		goto p
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	Fn9115(m, b+416, b+320)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = av
	Fn10116(m, b+304)
	a = m.M
p:
	U = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	y = base.I32_trunc_sat_f64_u(bf)
	n = j + y
	c = U
e:
	if G != 72 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z <= c {
		goto f
	}
	if uint32(z) <= uint32(c) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(V) <= uint32(c) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+W+c<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto r
	}
	v = base.F64_reinterpret_i64(f)
	r = 1
l:
	k = c + 1
	d = v
	h = r
g:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	aD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	ad = Fn10129(m, b+192, 111648, 1)
	a = m.M
	if ad == 0 {
		goto s
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	Fn10157(m, b+384, b+176, 428544, 4156368)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
		bj = *(*float64)(unsafe.Add(a, uint32(b)+384))
		*(*float64)(unsafe.Add(a, uint32(b)+432)) = bj
		c = k
		goto e
	}
a:
	return
f:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if a6 != 0 {
		goto t
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_trunc_sat_f64_u(bo) == 0 {
		goto u
	}
t:
	Fn10117(m)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	Fn9116(m, b+384, b+256)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto v
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bc
	Fn10004(m, l0, b+240, b+224)
	a = m.M
w:
	m.G0 = b + 2496
	return
q:
	az = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	Fn9207(m, b+384, b+288)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+392))
	w = *(*float64)(unsafe.Add(a, uint32(b)+384))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+416))
	o = j + base.I32_trunc_sat_f64_u(bi)
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(Z) < 3 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(aa) <= 2 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+ab)+16))
	if g == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(g) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
i:
	J = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(J+-1) {
		goto y
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+352))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) != 1 {
		k = c
		d = w
		h = s
		goto g
	}
	goto f
b:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(y)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	ax = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ax
	Fn9424(m, b+384, b+208, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+384))
	v = bh
	r = ay
	goto l
r:
	if f&4398046511104 == 0 {
		goto z
	}
	A = b + 384
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+384))
	L = bg
	q = aw
A:
	if base.I32_wrap_i64(q) != 0 {
		v = L
		r = q
		goto l
	}
	goto b
z:
	L = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	q = int64(uint64(f)>>43) & 255
	goto A
h:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = I
	goto i
x:
	if g&4398046511104 != 0 {
		B = b + 352
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto i
y:
	if J == 0 {
		k = c
		d = w
		h = s
		goto g
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	ac = Fn10003(m, b+272)
	a = m.M
	if ac != 0 {
		goto f
	}
	k = c
	d = w
	h = s
	goto g
s:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	Fn8719(m, b+384, b+160)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_eq(bk, float64(0)) != 0 {
		goto B
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if C != 72 {
		goto C
	}
	if h != 1 {
		goto j
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto m
	}
	e = base.I32_trunc_sat_f64_u(d)
D:
	if 2147483646 < uint32(e) {
		goto n
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto n
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+432))
	E = base.I32_trunc_sat_f64_u(bl)
	p = j + E
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ag) <= uint32(e) {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(ah) <= uint32(e) {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = *(*int64)(unsafe.Add(a, uint32(j+ai+e<<3)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto E
	}
	x = base.F64_reinterpret_i64(i)
	u = 1
o:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = x
	c = k
	goto e
B:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
	Fn9917(m, b+384, b+144, b+128, b+112)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a5
	c = k
	goto e
d:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bn = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = bn
	u = aX
	goto o
j:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	Fn9878(m, b+384, b+64, b+48)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
C:
	if C&-129 != 67 {
		goto j
	}
	if h != 1 {
		goto j
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aS
	Fn9060(m, b+384, b+96, b+80)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
m:
	if base.F64_gt(d, float64(0)) != 0 {
		goto F
	}
	D = 0
G:
	e = D
	goto D
F:
	D = -1
	goto G
n:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	Fn9878(m, b+384, b+32, b+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto d
c:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(E)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	aK = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	Fn9424(m, b+384, b, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto d
E:
	if i&4398046511104 == 0 {
		goto H
	}
	F = b + 384
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+384))
	P = bm
	t = aJ
I:
	if base.I32_wrap_i64(t) != 0 {
		x = P
		u = t
		goto o
	}
	goto c
H:
	P = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	t = int64(uint64(i)>>43) & 255
	goto I
v:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	goto w
}
func Fn3481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, i, r, g, j, R, d, t, S, T, U, V, W int32
	var X, Y, Z, aa, f, ab, k, ac, ad, u, ae, af, ag, h, l, ah int32
	var e, v, ai, aj, ak, al, am, an, n, ao, ap, aq, ar, as int32
	var c, w, at, au, av, aw, ax, x, ay, az, aA, aB, aC, aD, aE, aF int64
	var y, z, aG, aH, aI, aJ, aK, aL, aM, aN, aO, o, aP, aQ, aR, aS int64
	var aT, aU, A, aV, aW, aX, p, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, B, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, C, D int64
	var E, F, bk, s, G, H, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, I, J, bx, by, bz, bA, bB, K, L, q, bC, N float64
	O = m.G0
	b = O - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(P-(b+848)) < 131073 {
		goto b
	}
	Fn8678(m, b+848)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	r = i + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	bv = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = w
	at = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = at
	g = b + 608
	j = b + 496
	R = m.G0
	d = R - 48
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t == 6 {
		goto l
	}
	if t != 33 {
		goto m
	}
	au = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = av
	Fn8721(m, d+32, d+16)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = ax
	Fn8779(m, g, d)
	a = m.M
c:
	m.G0 = d + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(x+-1) {
		goto n
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+608))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 243456)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*float64)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(bw))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(U)>>4) & 1)
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto c
d:
	Fn9120(m, b+800, 4)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aB
	Fn10157(m, b+784, b+464, 376, 5476200)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aF
	Fn9306(m, b+592, b+448, b+432)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = -2251799813685248
	y = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	aG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	Fn9895(m, b+832, b+416, b+400, b+384, 0, b+584)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	Fn10157(m, b+816, b+368, 639584, 5476272)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(l1)
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	f = i + aa
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aM
	bx = *(*float64)(unsafe.Add(a, uint32(f)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bx
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aN
	by = *(*float64)(unsafe.Add(a, uint32(f)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = by
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aO
	bz = *(*float64)(unsafe.Add(a, uint32(f)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bz
	Fn9120(m, b+720, 2)
	a = m.M
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	aP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aU
	Fn9876(m, b+704, b+352, b+336, b+320, b+304)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn9120(m, b+688, 2)
	a = m.M
	bA = *(*float64)(unsafe.Add(a, uint32(b)+688))
	k = i + base.I32_trunc_sat_f64_u(bA)
	ac = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4693368118779576320
	ad = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ad)
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	if u != 0 {
		goto o
	}
	ae = Fn10115(m, 720960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+552)) = base.F64_convert_i32_u(ae)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	Fn9394(m, b+592, b+288, 2475312, b+272)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
p:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	aY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	Fn9876(m, b+672, b+256, b+240, b+224, b+208)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	h = b + 520
	l = b + 192
	ah = m.G0
	e = ah - 48
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if v == 6 {
		goto q
	}
	if v != 33 {
		goto r
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a7
	Fn8721(m, e+32, e+16)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = a9
	Fn8779(m, h, e)
	a = m.M
f:
	m.G0 = e + 48
	B = *(*int64)(unsafe.Add(a, uint32(b)+528))
	if 1 < uint64(B+-1) {
		goto s
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+520))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 243456)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if x == 0 {
		goto e
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	V = Fn10003(m, b+480)
	a = m.M
	if V == 0 {
		goto e
	}
	goto d
o:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(u)
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*float64)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+base.I32_trunc_sat_f64_u(bB))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(ak)>>4) & 1)
	goto f
r:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto f
g:
	Fn9120(m, b+656, 2)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	Fn10157(m, b+640, b+160, 376, 5476344)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	Fn9306(m, b+592, b+144, b+128)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	n = b + 112
	C = *(*int64)(unsafe.Add(a, uint32(n)+8))
	D = C + -1
	if 3 < uint64(D) {
		goto i
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto t
	}
	E = *(*int64)(unsafe.Add(a, uint32(n)))
	if 18444492273895866367 < uint64(E) {
		goto u
	}
	F = E
v:
	s = F
j:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = s
	G = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn9895(m, b+624, b+96, b+80, b+64, 1, b+512)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	Fn9870(m, b+592, b+48, b+32, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	Fn10015(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if B == 0 {
		goto h
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	al = Fn10003(m, b+176)
	a = m.M
	if al == 0 {
		goto h
	}
	goto g
k:
	s = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(N)) | -2251799813685248
	goto j
i:
	bC = *(*float64)(unsafe.Add(a, uint32(n)))
	N = bC
	goto k
t:
	q = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_ge(q, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		N = q
		goto k
	}
w:
	bk = Fn9997(m, q)
	a = m.M
	s = bk
	goto j
u:
	F = 9221120237041090560
	goto v
}
func Fn4198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, J, K, e, p, f, h, L, q, N, O, P, Q, R, S int32
	var T, U, d, V, r, W, X, s, t, Y, Z, aa, n, ab, ac, ad int32
	var ae, af, ag, ah, u, g, v, ai, aj, ak, al, am, an, ao int32
	var c, w, ap, aq, ar, x, y, as, at, au, av, o, i, j, aw, ax int64
	var ay, az, aA, aB, aC, aD, aE, aF, z, k, aG, aH, aI, A, B, l int64
	var aJ, C, D, E, aK, aL, aM, aN, F, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, G, aZ, a0, a1, a2, a3, a4, a5, H int64
	var a6, a7, a8, a9, ba, bb, bc, bd float64
	I = m.G0
	b = I - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+624)) < 131073 {
		goto b
	}
	Fn8678(m, b+624)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	e = Fn10114(m, l1, 3)
	a = m.M
	p = 2
	Fn9120(m, b+592, p)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	h = f + base.I32_trunc_sat_f64_u(a6)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(L)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	if q != 0 {
		goto c
	}
	N = Fn10115(m, 586368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(N)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	ap = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	Fn9394(m, b+608, b+384, 2343120, b+368)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	y = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	au = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	Fn9304(m, b+608, b+352, b+336, b+320)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = o
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = o
	if base.I32_wrap_i64(i) == 0 {
		goto e
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	Fn9166(m, b+560, b+304, 97168, b+288, 4505424, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if R == 0 {
		goto f
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	Fn9166(m, b+544, b+272, 585576, b+256, 4505496, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if T == 0 {
		goto g
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	Fn9166(m, b+448, b+240, 6328, b+224, 4505568, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = f + e
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	r = f + V
	z = int64(*(*uint8)(unsafe.Add(a, uint32(r)+896)))
	a7 = *(*float64)(unsafe.Add(a, uint32(r)+888))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a7
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	aG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aG
	Fn9881(m, b+576, b+208, b+192)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	Fn4199(m, b+448, b+176)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	A = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = a8
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(s)
	t = f + s
	B = int64(*(*uint8)(unsafe.Add(a, uint32(t)+912)))
	a9 = *(*float64)(unsafe.Add(a, uint32(t)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	Fn9881(m, b+448, b+160, b+144)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	Fn4199(m, b+448, b+128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+448))
	E = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ba
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	aa = 0
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	ab = Fn10113(m, n+5065, e)
	a = m.M
	ac = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(ab)
	Fn10056(m, e)
	a = m.M
	ad = Fn10113(m, n+5067, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae == aa {
		goto j
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	Fn9166(m, b+608, b+112, 97168, b+96, 4511472, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn10113(m, n+5068, e)
	a = m.M
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(ag)
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	Fn9166(m, b+448, b+80, 585576, b+64, 4511544, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aU
	u = 2
	Fn9120(m, b+448, u)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aW
	bb = *(*float64)(unsafe.Add(a, uint32(b)+576))
	g = f + base.I32_trunc_sat_f64_u(bb)
	bc = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = bc
	aX = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aX)
	bd = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = bd
	aY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(aY)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	if v != 0 {
		goto k
	}
	ai = Fn10115(m, 586616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(ai)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	Fn9394(m, b+448, b+48, 2343264, b+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
l:
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn9166(m, b+448, b+16, 6328, b, 4511616, 1)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		H = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
		*(*int64)(unsafe.Add(a, uint32(l0))) = H
		m.G0 = b + 2672
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(q)
	goto d
j:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(v)
	goto l
}
func Fn4547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var I, b, J, K, c, g, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, h, d, ab, e, f, ac, i, j, k, ad, ae int32
	var af, ag, ah, ai, aj int32
	var ak, l, n, o, p, q, r, s, t, al, am float64
	var u, an, ao, ap, v, w, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, aF, x, aG, aH, y, aI, aJ, z, A, aK, aL int64
	var B, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, C int64
	var D, a0, a1, E, a2, a3, a4, a5, a6, a7, F, G, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, H int64
	I = m.G0
	b = I - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+656)) < 131073 {
		goto f
	}
	Fn8678(m, b+656)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = c + l1
	ak = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(l1)
	u = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	an = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = an
	Fn10157(m, b+608, b+464, 376, 3210864)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ap
	Fn8763(m, b+576, b+448)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	w = 4688566620220555264
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	aq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = at
	Fn9218(m, b+592, b+432, b+416, b+400)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	Fn9924(m, b+544, b+384, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(x+-1) {
		goto k
	}
	l = *(*float64)(unsafe.Add(a, uint32(l4)))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto g
	}
h:
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	Y = Fn10129(m, b+160, 97528, 4)
	a = m.M
	if Y == 0 {
		goto b
	}
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	D = 4632937379169042432
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = D
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	Fn9906(m, b+496, b+144, b+128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(E+-1) {
		goto l
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+496))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto i
	}
b:
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	af = Fn10129(m, b+48, 97528, 4)
	a = m.M
	if af != 0 {
		goto m
	}
	be = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	ag = Fn10129(m, b+32, 123920, 6)
	a = m.M
	if ag == 0 {
		goto n
	}
m:
	bg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bh
o:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if ah == 0 {
		goto p
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	Fn9166(m, b+544, b+16, 148536, b, 3211080, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
d:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2704
	return
a:
	return
p:
	Fn10017(m, 42, 96824)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(y+-1) {
		goto q
	}
	o = *(*float64)(unsafe.Add(a, uint32(l5)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto e
	}
c:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aR
	U = Fn10129(m, b+208, 97528, 4)
	a = m.M
	if U == 0 {
		goto r
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aT
s:
	V = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if V == 0 {
		goto t
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	Fn9166(m, b+544, b+192, 146680, b+176, 3210936, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
k:
	if x == 0 {
		goto h
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	Q = Fn10003(m, b+288)
	a = m.M
	if Q == 0 {
		goto h
	}
	goto g
e:
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	A = 4634274385308418048
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = A
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	Fn9906(m, b+528, b+256, b+240)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(B+-1) {
		goto u
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+528))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) != 1 {
		goto c
	}
	goto d
q:
	if y == 0 {
		goto e
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aJ
	R = Fn10003(m, b+272)
	a = m.M
	if R != 0 {
		goto c
	}
	goto e
u:
	if B == 0 {
		goto c
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	T = Fn10003(m, b+224)
	a = m.M
	if T != 0 {
		goto d
	}
	goto c
r:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 4659149736375222272
	goto s
t:
	Fn10017(m, 42, 96824)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	h = 0
	al = *(*float64)(unsafe.Add(a, uint32(l2)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a4 == 7 {
		goto v
	}
	d = h
w:
	if d == 0 {
		e = h
		goto x
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = ab
x:
	if e == 0 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[29])))
	if int32(uint32(f)>>16) != e {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + ac
	j = f & 65535
	k = j << 3
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a5
	am = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = am
y:
	F = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	Fn9881(m, b+544, b+80, b+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
l:
	if E == 0 {
		goto b
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	aa = Fn10003(m, b+112)
	a = m.M
	if aa == 0 {
		goto b
	}
	goto i
v:
	d = base.I32_trunc_sat_f64_u(al)
	goto w
j:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	Fn9162(m, b+544, b+96, 227976, 3211008)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto y
n:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 4659149736375222272
	goto o
}
func Fn4796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, e, c, d, N, k, O, P, Q, l, R, f, S int32
	var T, U, n, V, W, X, Y, o, Z, aa, ab, ac, p, ad, ae, af int32
	var ag, ah, ai, aj int32
	var q, r, s, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, t, g, u, v, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, w int64
	var h, x, y, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, z, i, A int64
	var B, aS, aT, aU, aV, aW, aX, aY, aZ, C, D, E, j, F, G, a0 int64
	var a1, a2, a3, a4, a5, a6, H, a7, a8, a9, ba, I int64
	var bb, bc, bd, be, bf, bg, bh float64
	J = m.G0
	b = J - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+720)) < 131073 {
		goto b
	}
	Fn8678(m, b+720)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = q
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = e + c
	bb = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bb
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	k = e + N
	bc = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bc
	s = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	Fn10157(m, b+688, b+496, 127168, 5622576)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	Fn9876(m, b+672, b+480, b+464, b+448, b+432)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	l = e + Q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = at
	bd = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bd
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	Fn10157(m, b+672, b+416, 721928, 5622648)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ax
	f = *(*int32)(unsafe.Add(a, _consts[14]))
	S = Fn10113(m, f+6338, c)
	a = m.M
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	u = 4694607543261986816
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(S)
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	aC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
	Fn9933(m, b+672, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	n = e + U
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aD
	be = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = be
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	Fn10157(m, b+672, b+320, 721928, 5622936)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aH
	W = Fn10113(m, f+6339, c)
	a = m.M
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = w
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h
	x = 4694607680700940288
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(W)
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	aI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	aM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	Fn9933(m, b+672, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	o = e + Y
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aN
	bf = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bf
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	Fn10157(m, b+672, b+224, 721928, 5623224)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aR
	aa = Fn10113(m, f+6340, c)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	A = 4683978083319939072
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	aW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	Fn9933(m, b+672, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	p = e + ac
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aX
	bg = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bg
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	Fn10157(m, b+544, b+128, 721928, 5623584)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = C
	ae = Fn10113(m, f+6341, c)
	a = m.M
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	F = 4691882197534113792
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(ae)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	Fn9933(m, b+544, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	Fn10157(m, b+544, b+32, 721928, 5624088)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = H
	bh = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bh
	ah = Fn10113(m, f+6342, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ah)
	if base.I32_wrap_i64(H) != 0 {
		goto d
	}
	Fn10017(m, 42, 96824)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	Fn9166(m, b+672, b+16, 244040, b, 5624448, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2768
	return
}
func Fn4983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var I, b, J, K, L, N, p, f, O, q, P, Q, R, S, r, k int32
	var g, T, U, s, V, W, X, e, h, t, Y, l, u, Z, aa, ab int32
	var n, d, v, ac, ad, ae, af int32
	var c, ag, ah, w, o, ai, aj, x, ak, al, am, an, ao, y, ap, aq int64
	var z, A, ar, as, at, au, av, B, aw, ax, ay, az, aA, aB, aC, C int64
	var aD, aE, aF, aG, aH, D, i, aI, aJ, aK, aL, aM, aN, aO, aP, E int64
	var aQ, aR, aS, j, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var F, a5, a6, G, H, a7, a8, a9, ba, bb, bc float64
	I = m.G0
	b = I - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+640)) < 131073 {
		goto c
	}
	Fn8678(m, b+640)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	c = 0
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
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	Fn10157(m, b+512, b+384, 503200, 4380648)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = w
	o = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	F = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = F
	if o&4294967167 == 67 {
		goto e
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	Fn8719(m, b+512, b+368)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_eq(a5, float64(0)) != 0 {
		goto f
	}
e:
	Fn9120(m, b+592, 2)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	f = p + base.I32_trunc_sat_f64_u(a6)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = F
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(O)
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30])))
	if q != 0 {
		goto g
	}
	P = Fn10115(m, 503216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(P)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	ak = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	Fn9394(m, b+512, b+208, 2306112, b+192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
h:
	an = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ao
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	u = l + l1
	D = int64(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	ba = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ba
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	aI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	Fn9881(m, b+576, b+176, b+160)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	Fn10157(m, b+512, b+144, 6328, 4380720)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	Fn10157(m, b+512, b+128, 502328, 4380792)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	n = 2
	Fn9120(m, b+544, n)
	a = m.M
	bc = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d = l + base.I32_trunc_sat_f64_u(bc)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aP)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bb
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(n)
	v = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	if v != 0 {
		goto i
	}
	ac = Fn10115(m, 503264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(ac)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	Fn9394(m, b+512, b+112, 2306256, b+96)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
j:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	aV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	Fn9876(m, b+528, b+80, b+64, b+48, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto k
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	Fn10004(m, l0, b+16, b)
	a = m.M
l:
	m.G0 = b + 2688
	return
a:
	return
f:
	y = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(y+-1) {
		goto m
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+624))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto d
	}
	goto b
g:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(q)
	goto h
d:
	z = 4692369418624172032
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	ar = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	Fn8774(m, b+512, b+336, b+320)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_eq(a7, float64(0)) != 0 {
		goto n
	}
	r = 2
	Fn9120(m, b+512, r)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = at
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a8
	au = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = av
	Fn9120(m, b+560, r)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	g = k + base.I32_trunc_sat_f64_u(a9)
	T = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4692374503865450496
	U = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(U)
	s = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	if s != 0 {
		goto o
	}
	V = Fn10115(m, 503240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(V)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	aw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	Fn9394(m, b+512, b+304, 2306184, b+288)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
p:
	X = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	e = Fn10049(m, X, 72)
	a = m.M
	h = k + e
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e + 16
	t = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	az = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	Fn10109(m, e, t, b+272)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	Fn10109(m, e, 1, b+256)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(e)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	aD = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	Fn9309(m, b+608, b+240, b+224)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
m:
	if y == 0 {
		goto b
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aq
	R = Fn10003(m, b+352)
	a = m.M
	if R == 0 {
		goto b
	}
	goto d
n:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aH
	goto b
o:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(s)
	goto p
i:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(v)
	goto j
k:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	goto l
}
func Fn5024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aa, b, ab, ac, u, c, e, ad, f, o, ae, v, w, x, af, ag int32
	var y, g, ah, h, p, ai, z, A, B, aj, ak, C, al, D, i, am int32
	var j, q, an, E, F, G, ao, ap, aq, ar, as, H, k, at, l, r int32
	var au, I, J, K, av, aw, ax, ay int32
	var n, az, aA, aB, aC, aD, aE, s, t, L, N, aF, aG, aH, aI, aJ int64
	var aK, O, P, Q, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, R, a0, a1, d, S, T, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, be, U, V, bf, bg, bh, bi, W int64
	var bj, bk, bl, bm, bn, bo, bp, X, Y, Z, bq, br float64
	aa = m.G0
	b = aa - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ab-(b+496)) < 131073 {
		goto c
	}
	Fn8678(m, b+496)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aA
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aB == 7 {
		goto i
	}
	e = u
j:
	if e == 0 {
		f = u
		goto k
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ad
k:
	if f == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[33])))
	if int32(uint32(o)>>16) != f {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + ae
	w = o & 65535
	x = w << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aC
	bk = *(*float64)(unsafe.Add(a, uint32(v+x+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bk
l:
	s = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	L = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	Fn9870(m, b+400, b+320, b+304, b+288)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = 0
	bl = *(*float64)(unsafe.Add(a, uint32(l2)))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aH == 7 {
		goto m
	}
	g = y
n:
	if g == 0 {
		h = y
		goto o
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ah
o:
	if h == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[34])))
	if int32(uint32(p)>>16) != h {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	z = c + ai
	A = p & 65535
	B = A << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aI
	bm = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bm
p:
	O = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	Fn10157(m, b+448, b+256, 214544, 3426288)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = c + l1
	bn = *(*float64)(unsafe.Add(a, uint32(C)+1192))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bn
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(C)+1200)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	aP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	Fn9870(m, b+400, b+240, b+224, b+208)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aT
	D = 0
	bo = *(*float64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU == 7 {
		goto q
	}
	i = D
r:
	if i == 0 {
		j = D
		goto s
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = am
s:
	if j == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[35])))
	if int32(uint32(q)>>16) != j {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	E = c + an
	F = q & 65535
	G = F << 3
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	bp = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bp
t:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aZ
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(R+-1) {
		goto u
	}
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) != 1 {
		goto b
	}
v:
	Z = float64(6)
w:
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = Z
	S = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	T = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	Fn9933(m, b+416, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if ar == 0 {
		goto x
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	Fn9166(m, b+400, b+80, 135176, b+64, 3426432, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	H = 0
	bq = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bb == 7 {
		goto y
	}
	k = H
z:
	if k == 0 {
		l = H
		goto A
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = at
A:
	if l == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[36])))
	if int32(uint32(r)>>16) != l {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	I = c + au
	J = r & 65535
	K = J << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	br = *(*float64)(unsafe.Add(a, uint32(I+K+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = br
h:
	U = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	Fn10157(m, b+464, b+32, 214584, 3426576)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	Fn9881(m, b+400, b+16, b)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		W = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
		*(*int64)(unsafe.Add(a, uint32(l0))) = W
		m.G0 = b + 2544
		return
	}
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(bj)
	goto j
d:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	Fn9162(m, b+400, b+336, 268080, 3426144)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto l
m:
	g = base.I32_trunc_sat_f64_u(bl)
	goto n
e:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	Fn9162(m, b+400, b+272, 268152, 3426216)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto p
q:
	i = base.I32_trunc_sat_f64_u(bo)
	goto r
f:
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	Fn9162(m, b+400, b+192, 269648, 3426360)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto t
b:
	Z = float64(2)
	goto w
u:
	if R == 0 {
		goto b
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	ap = Fn10003(m, b+176)
	a = m.M
	if ap != 0 {
		goto v
	}
	goto b
x:
	Fn10017(m, 42, 96824)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	k = base.I32_trunc_sat_f64_u(bq)
	goto z
g:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	Fn9162(m, b+400, b+48, 268152, 3426504)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn5188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, e, c, d, N, k, O, P, Q, l, R, f, S int32
	var T, U, n, V, W, X, Y, o, Z, aa, ab, ac, p, ad, ae, af int32
	var ag, ah, ai, aj int32
	var q, r, s, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, t, g, u, v, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, w int64
	var h, x, y, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, z, i, A int64
	var B, aS, aT, aU, aV, aW, aX, aY, aZ, C, D, E, j, F, G, a0 int64
	var a1, a2, a3, a4, a5, a6, H, a7, a8, a9, ba, I int64
	var bb, bc, bd, be, bf, bg, bh float64
	J = m.G0
	b = J - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+720)) < 131073 {
		goto b
	}
	Fn8678(m, b+720)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = q
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = e + c
	bb = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bb
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	k = e + N
	bc = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bc
	s = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	Fn10157(m, b+688, b+496, 127168, 5638992)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	Fn9876(m, b+672, b+480, b+464, b+448, b+432)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	l = e + Q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = at
	bd = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bd
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	Fn10157(m, b+672, b+416, 721928, 5639064)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ax
	f = *(*int32)(unsafe.Add(a, _consts[14]))
	S = Fn10113(m, f+6392, c)
	a = m.M
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	u = 4694723747897147392
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(S)
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	aC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
	Fn9933(m, b+672, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	n = e + U
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aD
	be = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = be
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	Fn10157(m, b+672, b+320, 721928, 5639352)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aH
	W = Fn10113(m, f+6393, c)
	a = m.M
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = w
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h
	x = 4691882197534113792
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(W)
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	aI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	aM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	Fn9933(m, b+672, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	o = e + Y
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aN
	bf = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bf
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	Fn10157(m, b+672, b+224, 721928, 5639640)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aR
	aa = Fn10113(m, f+6394, c)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	A = 4694607543261986816
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	aW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	Fn9933(m, b+672, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	p = e + ac
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aX
	bg = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bg
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	Fn10157(m, b+544, b+128, 721928, 5639928)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = C
	ae = Fn10113(m, f+6395, c)
	a = m.M
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	F = 4694607680700940288
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(ae)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	Fn9933(m, b+544, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	Fn10157(m, b+544, b+32, 721928, 5640216)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = H
	bh = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bh
	ah = Fn10113(m, f+6396, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ah)
	if base.I32_wrap_i64(H) != 0 {
		goto d
	}
	Fn10017(m, 42, 96824)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	Fn9166(m, b+672, b+16, 244040, b, 5640936, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2768
	return
}
func Fn5362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var J, a, K, L, N, O, P, Q, R, S, g, T, U, V, W, X int32
	var Y, j, d, e, Z, f, h, aa, k, l, n, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj int32
	var c, o, ak, al, p, am, an, ao, i, ap, q, aq, ar, r, as, at int64
	var au, av, aw, ax, ay, az, s, t, u, v, aA, aB, w, x, aC, aD int64
	var y, aE, aF, aG, aH, aI, aJ, z, A, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, B, C, aU, aV, D, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, E int64
	var a8, a9, ba, F, G, bb, bc, H, I float64
	J = m.G0
	a = J - 2656
	m.G0 = a
	if 33030144 <= uint32(a+608) {
		goto d
	}
	K = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(K-(a+608)) < 131073 {
		goto d
	}
	Fn8678(m, a+608)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	c = 0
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
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if o == c {
		goto e
	}
	if o != 7 {
		goto j
	}
	a8 = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(a8) == 0 {
		goto e
	}
j:
	ak = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = al
	Fn10157(m, a+576, a+432, 97064, 3077016)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = p
	am = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = am
	if base.I32_wrap_i64(p) != 72 {
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = 1
	O = *(*int32)(unsafe.Add(b, _consts[0]))
	a9 = *(*float64)(unsafe.Add(b, uint32(a)+592))
	P = *(*int32)(unsafe.Add(b, uint32(O+base.I32_trunc_sat_f64_u(a9))))
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = base.F64_convert_i32_u(P)
	g = a + 576
f:
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = 1
	ba = *(*float64)(unsafe.Add(b, uint32(g)))
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = base.F64_add(ba, float64(-1))
l:
	au = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ax
	Fn9878(m, a+560, a+352, a+336)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = az
	Fn10157(m, a+496, a+320, 128032, 3077088)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = s
	Fn10157(m, a+496, a+304, 128016, 3077160)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = u
	aA = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aB
	Fn10157(m, a+496, a+288, 267064, 3077232)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = w
	aC = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aD
	Fn9881(m, a+464, a+272, a+256)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+472))
	if 1 < uint64(y+-1) {
		goto m
	}
	F = *(*float64)(unsafe.Add(b, uint32(a)+464))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto g
	}
h:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aT
	Fn10157(m, a+496, a+128, 267024, 3077448)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	aU = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aV
	Fn9881(m, a+448, a+112, a+96)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+456))
	if 1 < uint64(D+-1) {
		goto n
	}
	H = *(*float64)(unsafe.Add(b, uint32(a)+448))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto c
	}
b:
	E = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(b, uint32(l0))) = E
	m.G0 = a + 2656
	return
a:
	return
e:
	Fn10017(m, 42, 96968)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	an = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ao
	Fn9872(m, a+496, a+416)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = i
	ap = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ap
	if base.I32_wrap_i64(i) != 4 {
		goto o
	}
	q = 1
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = q
	aq = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ar
	r = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = q
	Fn9070(m, a+544, 1, a+384, a+368)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto l
o:
	if i == 1 {
		g = a + 576
		goto f
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = at
	Fn9067(m, a+496, a+400)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = a + 496
	goto f
g:
	j = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	bb = *(*float64)(unsafe.Add(b, uint32(l1)))
	aG = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if aG == 7 {
		goto p
	}
	e = j
q:
	if e == 0 {
		f = j
		goto r
	}
	Z = int32(*(*uint16)(unsafe.Add(b, uint32(d+e)+6)))
	f = Z
r:
	if f == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(b, uint32(d+f<<2&28)+uint32(_consts[37])))
	if int32(uint32(h)>>16) != f {
		goto i
	}
	aa = *(*int32)(unsafe.Add(b, uint32(d+e)+12))
	k = d + aa
	l = h & 65535
	n = l << 3
	aH = int64(*(*uint8)(unsafe.Add(b, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aH
	bc = *(*float64)(unsafe.Add(b, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = bc
s:
	z = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = z
	Fn10157(m, a+512, a+208, 245448, 3077376)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	aP = *(*int64)(unsafe.Add(b, uint32(l2)))
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aO
	Fn9876(m, a+496, a+192, a+176, a+160, a+144)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
m:
	if y == 0 {
		goto h
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aF
	Y = Fn10003(m, a+240)
	b = m.M
	if Y == 0 {
		goto h
	}
	goto g
p:
	e = base.I32_trunc_sat_f64_u(bb)
	goto q
i:
	aI = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aJ
	Fn9162(m, a+496, a+224, 221424, 3077304)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto s
c:
	aY = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aZ
	Fn10157(m, a+512, a+64, 267208, 3077520)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	a5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a))) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a4
	Fn9876(m, a+496, a+48, a+32, a+16, a)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
n:
	if D == 0 {
		goto b
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aX
	ah = Fn10003(m, a+80)
	b = m.M
	if ah == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5950(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, J, K, L, c, N, O, g, P, Q, R, S, T, U, h int32
	var V, W, X, Y, i, f, Z, k, aa, ab, ac, ad, l, ae int32
	var d, n, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, o int64
	var p, q, as, r, s, t, at, au, av, u, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH, v, w, j, e, aI, x, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, y, z, aR, aS int64
	var aT, A, aU, aV, aW, B, aX, C, D, E, aY, aZ, F, G, a0, H float64
	var a1 float64
	I = m.G0
	b = I - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+608)) < 131073 {
		goto d
	}
	Fn8678(m, b+608)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	c = L + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	aT = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n
	af = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	N = Fn10129(m, b+368, 450568, 1)
	a = m.M
	if N != 0 {
		goto j
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	O = Fn10129(m, b+352, 56016, 1)
	a = m.M
	if O == 0 {
		goto k
	}
j:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	A = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = base.I64_extend_i32_u(g)
	Fn5922(m, b+544, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if g&127 != 67 {
		goto l
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if ai&4294967167 != 67 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	Fn10122(m, b+528, b+304, b+288)
	a = m.M
e:
	aV = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = aV
	o = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto m
	}
	Fn10056(m, l1)
	a = m.M
m:
	R = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4693147666698207232
	Fn10056(m, l1)
	a = m.M
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
f:
	m.G0 = b + 2656
	return
a:
	return
k:
	aW = *(*float64)(unsafe.Add(a, uint32(c)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aW
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	as = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	Fn10157(m, b+560, b+272, 569672, 4489368)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	B = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = B
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	aX = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aX
	s = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	av = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = av
	Fn9870(m, b+464, b+256, b+240, b+224)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(u+-1) {
		goto n
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+464))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto g
	}
h:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+464)))
	F = *(*float64)(unsafe.Add(a, uint32(c)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = base.I64_extend_i32_u(i) & 255
	G = *(*float64)(unsafe.Add(a, uint32(c)+424))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	if j&127 != 67 {
		goto o
	}
	f = -32
p:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	if Z != base.I32_trunc_sat_f64_u(G) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))) = 0
q:
	k = f + 4
	if k != 0 {
		f = k
		goto p
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	aI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	Fn9068(m, b+528, b+128, b+112, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if i&255 == 4 {
		goto r
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if x&4294967295 != 4 {
		goto s
	}
r:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	Fn9070(m, b+512, 2, b+48, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
t:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	z = 4693146704625532928
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	aR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	Fn5923(m, l0, l1, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto f
b:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	Fn9559(m, b+528, b+336, b+320)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto e
l:
	if g != 1 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if an != 1 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	aU = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_add(A, aU)
	goto e
g:
	E = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = E
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = base.I64_extend_i32_u(h)
	Fn5922(m, b+480, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h&127 != 67 {
		goto u
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if ay&4294967167 != 67 {
		goto c
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	Fn10122(m, b+448, b+160, b+144)
	a = m.M
v:
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+448))
	v = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = aZ
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto i
	}
	Fn10056(m, l1)
	a = m.M
i:
	Y = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4693147872856637440
	Fn10056(m, l1)
	a = m.M
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto f
n:
	if u == 0 {
		goto h
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ax
	U = Fn10003(m, b+208)
	a = m.M
	if U == 0 {
		goto h
	}
	goto g
c:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	Fn9559(m, b+448, b+192, b+176)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto v
u:
	if h != 1 {
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if aD != 1 {
		goto c
	}
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(W)
	aY = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = base.F64_add(E, aY)
	goto i
s:
	if i&255 == 1 {
		H = F
		goto w
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	Fn9067(m, b+448, b+80)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	H = a0
w:
	if x == 1 {
		l = b + 528
		goto x
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	Fn9067(m, b+400, b+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = b + 400
x:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	a1 = *(*float64)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_mul(H, a1)
	goto t
}
func Fn7206(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, ab, ac, u, c, e, ad, f, o, ae, v, w, x, af, ag int32
	var y, g, ah, h, p, ai, z, A, B, aj, ak, C, i, al, j, q int32
	var am, D, E, F, an, ao, ap, aq, ar, as, G, k, at, l, r, au int32
	var H, I, J, av, n, aw, ax, K, ay, az, aA int32
	var d, aB, aC, aD, aE, L, N, aF, aG, aH, aI, aJ, aK, s, t, aL int64
	var aM, aN, aO, O, P, Q, aP, aQ, aR, aS, aT, aU, R, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, S, T, U, a4, a5, a6, V, W, a7, a8 int64
	var a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk, X, Y, Z, bl, bm, bn float64
	aa = m.G0
	b = aa - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ab-(b+480)) < 131073 {
		goto c
	}
	Fn8678(m, b+480)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*float64)(unsafe.Add(a, uint32(l1)))
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aB == 7 {
		goto i
	}
	e = u
j:
	if e == 0 {
		f = u
		goto k
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ad
k:
	if f == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[40])))
	if int32(uint32(o)>>16) != f {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + ae
	w = o & 65535
	x = w << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	bg = *(*float64)(unsafe.Add(a, uint32(v+x+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bg
l:
	L = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aG
	Fn9881(m, l0, b+304, b+288)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = 0
	bh = *(*float64)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aH == 7 {
		goto m
	}
	g = y
n:
	if g == 0 {
		h = y
		goto o
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ah
o:
	if h == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[41])))
	if int32(uint32(p)>>16) != h {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	z = c + ai
	A = p & 65535
	B = A << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	bi = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bi
p:
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	Fn10157(m, b+432, b+256, 214544, 3407856)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = 0
	bj = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aL == 7 {
		goto q
	}
	i = C
r:
	if i == 0 {
		j = C
		goto s
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = al
s:
	if j == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[42])))
	if int32(uint32(q)>>16) != j {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	D = c + am
	E = q & 65535
	F = E << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aM
	bk = *(*float64)(unsafe.Add(a, uint32(D+F+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bk
t:
	O = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	Fn10157(m, b+400, b+224, 292424, 3408000)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(Q+-1) {
		goto u
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+400))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto g
	}
b:
	Z = float64(0)
v:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = Z
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	Fn9870(m, b+368, b+160, b+144, b+128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	G = 0
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a0 == 7 {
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
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[43])))
	if int32(uint32(r)>>16) != l {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	H = c + au
	I = r & 65535
	J = I << 3
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a1
	bm = *(*float64)(unsafe.Add(a, uint32(H+J+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bm
z:
	S = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	Fn9120(m, b+416, 2)
	a = m.M
	bn = *(*float64)(unsafe.Add(a, uint32(b)+416))
	n = c + base.I32_trunc_sat_f64_u(bn)
	aw = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4681500058988838912
	ax = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(ax)
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	if K != 0 {
		goto A
	}
	ay = Fn10115(m, 294712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(ay)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	Fn9394(m, b+368, b+96, 2221296, b+80)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
B:
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	W = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = W
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	Fn9933(m, b+368, b+64, b+48, b+32, b+16, b)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		m.G0 = b + 2528
		return
	}
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(bf)
	goto j
d:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aE
	Fn9162(m, b+368, b+320, 269624, 3407712)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto l
m:
	g = base.I32_trunc_sat_f64_u(bh)
	goto n
e:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	Fn9162(m, b+368, b+272, 268120, 3407784)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto p
q:
	i = base.I32_trunc_sat_f64_u(bj)
	goto r
f:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
	Fn9162(m, b+368, b+240, 149184, 3407928)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto t
g:
	aR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	Fn10157(m, b+384, b+192, 97528, 3408072)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	ar = Fn10129(m, b+176, 102208, 10)
	a = m.M
	if ar != 0 {
		Z = float64(8)
		goto v
	}
	goto b
u:
	if Q == 0 {
		goto b
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	ap = Fn10003(m, b+208)
	a = m.M
	if ap == 0 {
		goto b
	}
	goto g
w:
	k = base.I32_trunc_sat_f64_u(bl)
	goto x
h:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	Fn9162(m, b+368, b+112, 270008, 3408144)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(K)
	goto B
}
func Fn7842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, Z, aa, s, c, e, ab, f, n, ac, t, u, v, ad, ae int32
	var w, g, af, h, o, ag, x, y, z, ah, ai, aj, ak, A, i, al int32
	var j, p, am, B, C, D, an, ao, ap, E, k, aq, l, q, ar, F int32
	var G, H, as, at, r, au, av, aw, ax int32
	var d, ay, az, aA, aB, aC, aD, I, J, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, K, L, N, aM, aN, aO, aP, aQ, aR, O, P, aS, aT, aU, aV int64
	var aW, aX, Q, aY, aZ, a0, a1, a2, a3, a4, a5, R, a6, a7, S, a8 int64
	var a9, T, ba, bb, U, bc, bd, be, bf, bg, bh, bi, bj, V int64
	var bk, bl, bm, bn, W, X, bo, bp, bq, br, bs, bt float64
	Y = m.G0
	b = Y - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+464)) < 131073 {
		goto e
	}
	Fn8678(m, b+464)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = az
	s = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*float64)(unsafe.Add(a, uint32(l2)))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aA == 7 {
		goto k
	}
	e = s
l:
	if e == 0 {
		f = s
		goto m
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ab
m:
	if f == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[45])))
	if int32(uint32(n)>>16) != f {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	t = c + ac
	u = n & 65535
	v = u << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	bl = *(*float64)(unsafe.Add(a, uint32(t+v+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bl
n:
	I = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	Fn9870(m, b+448, b+288, b+272, b+256)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	w = 0
	bm = *(*float64)(unsafe.Add(a, uint32(l2)))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aI == 7 {
		goto o
	}
	g = w
p:
	if g == 0 {
		h = w
		goto q
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = af
q:
	if h == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[46])))
	if int32(uint32(o)>>16) != h {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	x = c + ag
	y = o & 65535
	z = y << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aJ
	bn = *(*float64)(unsafe.Add(a, uint32(x+z+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bn
r:
	K = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	Fn10157(m, b+416, b+224, 444368, 3979752)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(N+-1) {
		goto s
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+416))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto b
	}
h:
	E = 0
	br = *(*float64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aY == 7 {
		goto t
	}
	k = E
u:
	if k == 0 {
		l = E
		goto v
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aq
v:
	if l == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[47])))
	if int32(uint32(q)>>16) != l {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	F = c + ar
	G = q & 65535
	H = G << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aZ
	bs = *(*float64)(unsafe.Add(a, uint32(F+H+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bs
w:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	Fn10157(m, b+400, b+112, 3152, 3979968)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if r < 6 {
		goto c
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bt) == 0) != 0 {
		goto c
	}
	if r|128 == 195 {
		goto c
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	S = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9293(m, b+384, b+96, b+80)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
x:
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	ba = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	U = 4691462596409163776
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	Fn9233(m, b+368, b+64, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	Fn9870(m, b+352, b+32, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ax == 0 {
		goto y
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
d:
	m.G0 = b + 2512
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(bk)
	goto l
f:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
	Fn9162(m, b+352, b+304, 447672, 3979608)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(bm)
	goto p
g:
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	Fn9162(m, b+352, b+240, 444352, 3979680)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto r
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if ak != 0 {
		goto z
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.I32_trunc_sat_f64_u(bo) == 0 {
		goto h
	}
z:
	A = 0
	bp = *(*float64)(unsafe.Add(a, uint32(l2)))
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aO == 7 {
		goto A
	}
	i = A
B:
	if i == 0 {
		j = A
		goto C
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = al
C:
	if j == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[48])))
	if int32(uint32(p)>>16) != j {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	B = c + am
	C = p & 65535
	D = C << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	bq = *(*float64)(unsafe.Add(a, uint32(B+D+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bq
D:
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aS
	Fn9870(m, b+352, b+176, b+160, b+144)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto E
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	goto d
s:
	if N == 0 {
		goto b
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aj = Fn10003(m, b+208)
	a = m.M
	if aj != 0 {
		goto h
	}
	goto b
A:
	i = base.I32_trunc_sat_f64_u(bp)
	goto B
j:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	Fn9162(m, b+352, b+192, 444072, 3979824)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto D
E:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto d
t:
	k = base.I32_trunc_sat_f64_u(br)
	goto u
i:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	Fn9162(m, b+352, b+128, 444072, 3979896)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto w
c:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a9
	goto x
y:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto d
}
func Fn8384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R int32
	var c, i, S, T, U, V, W, X, j, k, Y, Z, aa, ab, l, ac int64
	var ad, ae, af, g, ag, n, ah, ai, aj, ak, al, am, h, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, aK, o, p, f, e, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, q, d, r, s, t, u, aZ, a0 int64
	var a1, a2, v, w, a3, x, y float64
	z = m.G0
	b = z - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+720)) < 131073 {
		goto c
	}
	Fn8678(m, b+720)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if i == c {
		goto d
	}
	if i != 7 {
		goto l
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(a1) == 0 {
		goto d
	}
l:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = T
	Fn10157(m, b+704, b+352, 504008, 4418664)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = V
	Fn10157(m, b+688, b+336, 149184, 4418736)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	Fn10157(m, l0, b+320, 507416, 4418808)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto m
	}
	if j != 7 {
		goto e
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(a2) != 0 {
		goto e
	}
m:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = k
n:
	l = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(l+-1) {
		goto o
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+672))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto f
	}
g:
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	s = 4692593031801470976
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	u = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	Fn9118(m, b+576, b+64, b+48, b+32, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	Fn10015(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	m.G0 = b + 2768
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
d:
	Fn10017(m, 42, 96968)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	Fn9878(m, b+672, b+304, b+288)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto n
f:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	Fn10157(m, b+496, b+256, 316048, 4418880)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	ag = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	if g == 0 {
		goto p
	}
	if g != 7 {
		goto i
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(a3) != 0 {
		goto i
	}
p:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = n
q:
	h = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	an = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = an
	if 1 < uint64(h+-1) {
		goto r
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+672))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto j
	}
	goto b
o:
	if l == 0 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	G = Fn10003(m, b+272)
	a = m.M
	if G == 0 {
		goto g
	}
	goto f
i:
	ah = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	Fn9878(m, b+496, b+240, b+224)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = am
	goto q
j:
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if as&4294967167 != 67 {
		goto s
	}
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = au
t:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if az&4294967167 != 67 {
		goto u
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aB
v:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aG&4294967167 != 67 {
		goto w
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aI
k:
	o = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = p
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	aL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 4692461915039858688
	aN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4692593718996238336
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4692461777600905216
	Fn10143(m, b+592, 7, b+384)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	aR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	aV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	Fn9933(m, b+496, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto h
r:
	if h == 0 {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	J = Fn10003(m, b+208)
	a = m.M
	if J == 0 {
		goto b
	}
	goto j
s:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	Fn9072(m, b+496, b+192)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto t
u:
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	Fn9072(m, b+496, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto v
w:
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	Fn9072(m, b+496, b+160)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn8397(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, b, aa, ab, u, c, e, ac, f, g, ad, h, r, ae, v, w int32
	var x, af, ag, y, i, ah, j, s, ai, z, A, B, aj, ak, C, k int32
	var al, l, t, am, D, E, F, an, ao, n, ap, aq, G, ar, as, at int32
	var au, av, aw, o, ax, H, ay, az, aA int32
	var d, aB, aC, aD, aE, I, aF, aG, aH, J, K, L, aI, aJ, aK, N int64
	var O, P, aL, aM, aN, Q, R, S, aO, aP, aQ, T, U, p, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, V, a2, a3, a4, q, a5, a6 int64
	var a7, a8, a9, ba int64
	var bb, bc, W, bd, X, be, Y, bf, bg, bh, bi float64
	Z = m.G0
	b = Z - 2608
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l1
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	f = c + ac
	bb = *(*float64)(unsafe.Add(a, uint32(f)+1592))
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bb
	bc = *(*float64)(unsafe.Add(a, uint32(f)+1608))
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bc
	Fn9120(m, b+496, 2)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aE
	W = *(*float64)(unsafe.Add(a, uint32(e)+72))
	I = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = W
	if I == 7 {
		goto h
	}
	g = u
i:
	if g == 0 {
		h = u
		goto j
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ad
j:
	if h == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[50])))
	if int32(uint32(r)>>16) != h {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	v = c + ae
	w = r & 65535
	x = w << 3
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	bd = *(*float64)(unsafe.Add(a, uint32(v+x+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bd
k:
	J = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	ag = Fn10129(m, b+288, 835816, 7)
	a = m.M
	if ag != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	L = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	X = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	y = 0
	if L == 7 {
		goto l
	}
	i = y
m:
	if i == 0 {
		j = y
		goto n
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ah
n:
	if j == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[51])))
	if int32(uint32(s)>>16) != j {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	z = c + ai
	A = s & 65535
	B = A << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aI
	be = *(*float64)(unsafe.Add(a, uint32(z+B+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = be
o:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	ak = Fn10129(m, b+256, 835832, 7)
	a = m.M
	if ak != 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(l1)
	P = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	Y = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = P
	C = 0
	if P == 7 {
		goto p
	}
	k = C
q:
	if k == 0 {
		l = C
		goto r
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = al
r:
	if l == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[52])))
	if int32(uint32(t)>>16) != l {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	D = c + am
	E = t & 65535
	F = E << 3
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aL
	bf = *(*float64)(unsafe.Add(a, uint32(D+F+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = bf
s:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	ao = Fn10129(m, b+224, 835848, 11)
	a = m.M
	if ao == 0 {
		goto t
	}
d:
	Fn9120(m, b+432, 2)
	a = m.M
	bg = *(*float64)(unsafe.Add(a, uint32(b)+432))
	n = c + base.I32_trunc_sat_f64_u(bg)
	ap = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4658498825491578880
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aq)
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	if G != 0 {
		goto u
	}
	ar = Fn10115(m, 835864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ar)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	Fn9394(m, b+2592, b+208, 2530176, b+192)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
g:
	T = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = U
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	aR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	aT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	Fn9876(m, b+2592, b+176, b+160, b+144, b+128)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aW
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if au != 9 {
		goto v
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	Fn8799(m, b+416, b+96)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
w:
	bh = *(*float64)(unsafe.Add(a, uint32(b)+416))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	Fn9120(m, b+400, 2)
	a = m.M
	bi = *(*float64)(unsafe.Add(a, uint32(b)+400))
	o = c + base.I32_trunc_sat_f64_u(bi)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(a1)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = bh
	ax = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(ax)
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	if H != 0 {
		goto x
	}
	ay = Fn10115(m, 835888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(ay)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	Fn9394(m, b+2592, b+80, 2530248, b+64)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
y:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		m.G0 = b + 2608
		return
	}
a:
	return
h:
	g = base.I32_trunc_sat_f64_u(W)
	goto i
c:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	Fn9162(m, b+384, b+304, 149488, 5781192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto k
t:
	Fn9120(m, b+432, 2)
	a = m.M
	goto g
l:
	i = base.I32_trunc_sat_f64_u(X)
	goto m
e:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	Fn9162(m, b+2592, b+272, 149488, 5781264)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto o
p:
	k = base.I32_trunc_sat_f64_u(Y)
	goto q
f:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aN
	Fn9162(m, b+2592, b+240, 149488, 5781336)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto s
u:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(G)
	goto g
v:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	Fn10157(m, b+416, b+112, 46288, 5781408)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(H)
	goto y
}
func Fn8511(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, b, ah, ai, u, c, e, aj, f, p, ak, v, w, x, al, am int32
	var y, g, an, h, q, ao, z, A, B, ap, aq, C, i, ar, j, r int32
	var as, D, E, F, at, au, G, k, av, l, s, aw, H, I, J, ax int32
	var ay, az, K, n, aA, o, t, aB, L, N, O, aC, aD int32
	var d, aE, aF, aG, aH, P, Q, aI, aJ, aK, aL, aM, aN, R, S, T int64
	var U, aO, aP, aQ, aR, V, W, aS, aT, aU, aV, aW, aX, aY, aZ, X int64
	var Y, a0, a1, a2, a3, a4, a5, Z, a6, a7, a8, a9, ba, bb, bc, bd int64
	var aa, ab, ac, ad, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, ae, af, bs, bt float64
	ag = m.G0
	b = ag - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ah-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	d = 0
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
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*float64)(unsafe.Add(a, uint32(l1)))
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aE == 7 {
		goto k
	}
	e = u
l:
	if e == 0 {
		f = u
		goto m
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aj
m:
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[54])))
	if int32(uint32(p)>>16) != f {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + ak
	w = p & 65535
	x = w << 3
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aF
	bl = *(*float64)(unsafe.Add(a, uint32(v+x+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bl
n:
	P = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Fn10157(m, b+400, b+288, 262944, 3287184)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aJ
	y = 0
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aK == 7 {
		goto o
	}
	g = y
p:
	if g == 0 {
		h = y
		goto q
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = an
q:
	if h == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[55])))
	if int32(uint32(q)>>16) != h {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	z = c + ao
	A = q & 65535
	B = A << 3
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aL
	bn = *(*float64)(unsafe.Add(a, uint32(z+B+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bn
r:
	R = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	Fn10157(m, b+352, b+256, 262992, 3287328)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	C = 0
	bo = *(*float64)(unsafe.Add(a, uint32(l1)))
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aO == 7 {
		goto s
	}
	i = C
t:
	if i == 0 {
		j = C
		goto u
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ar
u:
	if j == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[56])))
	if int32(uint32(r)>>16) != j {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	D = c + as
	E = r & 65535
	F = E << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	bp = *(*float64)(unsafe.Add(a, uint32(D+F+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bp
v:
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	Fn9870(m, b+368, b+224, b+208, b+192)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	G = 0
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aW == 7 {
		goto w
	}
	k = G
x:
	if k == 0 {
		l = G
		goto y
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = av
y:
	if l == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[57])))
	if int32(uint32(s)>>16) != l {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	H = c + aw
	I = s & 65535
	J = I << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aX
	br = *(*float64)(unsafe.Add(a, uint32(H+J+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = br
z:
	X = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	Fn9876(m, b+336, b+160, b+144, b+128, b+112)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(Z+-1) {
		goto A
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+336))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto g
	}
h:
	K = 0
	bs = *(*float64)(unsafe.Add(a, uint32(l1)))
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ba == 7 {
		goto B
	}
	n = K
C:
	if n == 0 {
		o = K
		goto D
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aA
D:
	if o == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[58])))
	if int32(uint32(t)>>16) != o {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	L = c + aB
	N = t & 65535
	O = N << 3
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bb
	bt = *(*float64)(unsafe.Add(a, uint32(L+O+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bt
j:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ab
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	ad = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bi = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
E:
	m.G0 = b + 2496
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(bk)
	goto l
c:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	Fn9162(m, b+352, b+304, 245536, 3287112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(bm)
	goto p
d:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aN
	Fn9162(m, b+352, b+272, 245536, 3287256)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto r
s:
	i = base.I32_trunc_sat_f64_u(bo)
	goto t
e:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	Fn9162(m, b+352, b+240, 290008, 3287400)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto v
w:
	k = base.I32_trunc_sat_f64_u(bq)
	goto x
f:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	Fn9162(m, b+352, b+176, 289696, 3287472)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto z
g:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	goto E
A:
	if Z == 0 {
		goto h
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	az = Fn10003(m, b+96)
	a = m.M
	if az == 0 {
		goto h
	}
	goto g
B:
	n = base.I32_trunc_sat_f64_u(bs)
	goto C
i:
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	Fn9162(m, b+352, b+80, 290064, 3287544)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn8939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bf, c, bg, f, E, F, an, bh, G, H, t, ao, ap, u, T, aq int32
	var ar, U, as, at, au, d, av, aw, n, I, V, W, X, Y, ax, v int32
	var Z, bi, ay, k, g, az, aA, aB, aC, aD, bj, p, w, bk, bl, bm int32
	var aa, bn, aE, ab, J, bo, bp, aF, bq, br, bs, bt, aG, aH, ac, K int32
	var bu, bv, bw, aI, bx, q, x, by, bz, bA, ad, bB, aJ, ae, L, bC int32
	var bD, aK, bE, bF, bG, bH, r, aL, y, aM, af, ag, aN, bI, aO, aP int32
	var aQ, h, e, i, bJ, bK, aR, aS, b, aT, ah, aU, aV, l, bL, bM int32
	var bN, bO, N, bP, bQ, bR, bS, aW, aX, aY, ai, aZ, bT, bU, O, z int32
	var P, Q, A, aj, bV, bW, bX, R, ak, a0, al, bY, a1, a2, a3, bZ int32
	var b0, a4, a5, B, C, a6, am, a7, a8, a9, ba, bb int32
	var b1, b2, b3, b4, b5, b6, b7, D, b8, b9, bc, ca, cb, cc, cd, bd int64
	var ce, cf int64
	var cg, S, s, j, be, o float64
	_, _, _, _, _, _ = bl, bq, bt, bz, bE, bH
	bf = m.G0
	c = bf - 32
	m.G0 = c
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b1&4294967167 != 67 {
		goto w
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b3
x:
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = b7
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = base.I32_trunc_sat_f64_u(cg)
	F = f + E
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	if an != -1 {
		d = an
		goto h
	}
	S = float64(0)
	bh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f+(bh-G)+-4)))
	if H < 0 {
		j = S
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= t {
		goto y
	}
	u = 1
c:
	T = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if -1 < T {
		goto z
	}
	if H < G {
		j = S
		goto b
	}
	s = base.F64_floor(base.F64_div(base.F64_convert_i32_s(H-G), base.F64_convert_i32_u(u)))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto i
	}
	U = base.I32_trunc_sat_f64_s(s)
A:
	if U < 0 {
		j = S
		goto b
	}
	as = U
B:
	j = base.F64_convert_i32_u(as)
b:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto j
	}
	d = base.I32_trunc_sat_f64_s(j)
h:
	av = 2147483647
	if uint32(E) < uint32(av) {
		goto C
	}
	aw = av
D:
	n = f + aw
	D = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if D != 67 {
		goto E
	}
	if 1 <= d {
		goto F
	}
	g = 0
k:
	be = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_ne(be, float64(0)) != 0 {
		goto G
	}
	az = 9
H:
	if D != 67 {
		goto I
	}
	aA = az
J:
	aB = g + aA*(d-g)
	aC = aB + 6
	if uint32(aC) < 8193 {
		goto K
	}
	aD = 195
	bj = m.G0
	p = bj - 32
	m.G0 = p
	w = aC
l:
	bk = *(*int32)(unsafe.Add(a, _consts[59]))
	if bk != 0 {
		goto L
	}
	Fn10023(m)
	a = m.M
	goto l
w:
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = b5
	Fn9072(m, c+16, c)
	a = m.M
	bg = m.ExcPending
	if bg == 0 {
		goto x
	}
m:
	return
y:
	if !(85 <= uint32(t)) {
		u = 2
		goto c
	}
	if !(87 <= uint32(t)) {
		u = 4
		goto c
	}
	if t == 90 {
		goto M
	}
	ao = 8
N:
	if t == 89 {
		goto O
	}
	ap = ao
P:
	u = ap
	goto c
M:
	ao = 4
	goto N
O:
	ap = 2
	goto P
i:
	if base.F64_lt(s, float64(0)) != 0 {
		goto Q
	}
	aq = 2147483647
R:
	if base.F64_ne(s, s) != 0 {
		goto S
	}
	ar = aq
T:
	U = ar
	goto A
z:
	if T*u+G <= H {
		as = T
		goto B
	}
	j = S
	goto b
Q:
	aq = -2147483648
	goto R
S:
	ar = 0
	goto T
j:
	if base.F64_lt(j, float64(0)) != 0 {
		goto U
	}
	at = 2147483647
V:
	if base.F64_ne(j, j) != 0 {
		goto W
	}
	au = at
X:
	d = au
	goto h
U:
	at = -2147483648
	goto V
W:
	au = 0
	goto X
C:
	aw = E
	goto D
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(bb)
	m.G0 = c + 32
	return
a:
	if D == 67 {
		g = k
		goto k
	}
	if k == d {
		bb = E
		goto n
	}
	g = k
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax
	if d < 1 {
		k = ax
		goto a
	}
	v = 0
Y:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(n+4+v))))
	if Z < 0 {
		k = v
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+16+int32(uint32(Z)>>3)&536870908)))
	if int32(uint32(bi)>>(uint(Z)%32))&1 == 0 {
		k = v
		goto a
	}
	ay = v + 1
	if d != ay {
		v = ay
		goto Y
	}
	k = d
	goto a
F:
	I = 0
	V = n + 4
Z:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if uint32((W+-128)&65535) < 65440 {
		k = I
		goto a
	}
	switch int32(uint32(W+-32)>>5) + -1 {
	case 0:
		X = l3
		goto o
	case 1:
		goto aa
	default:
	}
	X = l2
o:
	if int32(uint32(X)>>(uint(W)%32))&1 == 0 {
		k = I
		goto a
	}
	Y = I + 1
	if Y < d {
		I = Y
		V = V + 2
		goto Z
	}
	k = Y
	goto a
aa:
	X = l4
	goto o
d:
	aL = 2147483647
	if uint32(r) < uint32(aL) {
		goto ab
	}
	y = aL
ac:
	if D != 67 {
		goto ad
	}
	if g < 1 {
		goto e
	}
	aM = 4
	af = n + aM
	ag = y + f + aM
	aN = g
ae:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(bI)
	aO = aN + -1
	if aO != 0 {
		af = af + 2
		ag = ag + 1
		aN = aO
		goto ae
	}
e:
	aQ = y + g
	if d <= g {
		a7 = aQ
		goto af
	}
	h = f + 56952
	e = g
	i = aQ
ag:
	if D != 67 {
		goto ah
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(n+e<<1)+4)))
	o = base.F64_convert_i32_u(bJ)
ai:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto p
	}
	b = base.I32_trunc_sat_f64_s(o)
aj:
	aT = b + -32
	if 95 < uint32(aT) {
		goto q
	}
	switch int32(uint32(aT)>>5) + -1 {
	case 0:
		ah = l3
		goto r
	case 1:
		goto ak
	default:
	}
	ah = l2
r:
	if int32(uint32(ah)>>(uint(b)%32))&1 == 0 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(f+i)+4)) = uint8(b)
	aU = i + 1
	if aU < i {
		goto al
	}
	aV = aU
am:
	B = e
	C = aV
f:
	a6 = B + 1
	if a6 < B {
		goto an
	}
	am = a6
ao:
	if am < d {
		e = am
		i = C
		goto ag
	}
	a7 = C
af:
	a8 = a7 - y
	a9 = 0
	if a9 < a8 {
		goto ap
	}
	ba = a9
aq:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = ba
	bb = r
	goto n
K:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aB+13)>>3))+uint32(_consts[60]))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[61]))))
	ac = aG * 12
	K = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[62])))
	bu = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[63])))
	if uint32(bu) <= uint32(K) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[62]))) = K + aH
	bv = *(*int32)(unsafe.Add(a, _consts[64]))
	bw = 195
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(K)>>4)))) = uint8(bw)
	r = K
	goto d
G:
	az = 6
	goto H
I:
	aA = 3
	goto J
as:
	r = aF
	goto d
at:
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = br
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	cb = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(cb) >> 20)
	bs = *(*int32)(unsafe.Add(a, _consts[67]))
	bt = Fn9991(m, bs, 33555012, p)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = p + 32
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[62]))) = J + aE
	bp = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(J)>>4)))) = uint8(aD)
	aF = J
	goto s
L:
	bl = 0
	b8 = *(*int64)(unsafe.Add(a, _consts[68]))
	b9 = *(*int64)(unsafe.Add(a, _consts[69]))
	bc = b8 + b9
	ca = Fn10050(m)
	a = m.M
	if bc < ca {
		goto av
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn10051(m, bc)
	a = m.M
av:
	if !(uint32(w) < 8193) {
		bm = Fn10052(m, w, aD)
		a = m.M
		aF = bm
		goto s
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[60]))))
	bn = Fn10048(m, aa)
	a = m.M
	if bn == 0 {
		goto at
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[61]))))
	ab = aa * 12
	J = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[62])))
	bo = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[63])))
	if uint32(bo) <= uint32(J) {
		w = aE
		goto l
	}
	goto au
ar:
	aI = 195
	bx = m.G0
	q = bx - 32
	m.G0 = q
	x = aH
t:
	by = *(*int32)(unsafe.Add(a, _consts[59]))
	if by != 0 {
		goto aw
	}
	Fn10023(m)
	a = m.M
	goto t
ax:
	r = aK
	goto d
ay:
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = bF
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	cf = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(cf) >> 20)
	bG = *(*int32)(unsafe.Add(a, _consts[67]))
	bH = Fn9991(m, bG, 33555012, q)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = q + 32
	goto ax
az:
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[62]))) = L + aJ
	bD = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*uint8)(unsafe.Add(a, uint32(bD+int32(uint32(L)>>4)))) = uint8(aI)
	aK = L
	goto u
aw:
	bz = 0
	cc = *(*int64)(unsafe.Add(a, _consts[68]))
	cd = *(*int64)(unsafe.Add(a, _consts[69]))
	bd = cc + cd
	ce = Fn10050(m)
	a = m.M
	if bd < ce {
		goto aA
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn10051(m, bd)
	a = m.M
aA:
	if !(uint32(x) < 8193) {
		bA = Fn10052(m, x, aI)
		a = m.M
		aK = bA
		goto u
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[60]))))
	bB = Fn10048(m, ad)
	a = m.M
	if bB == 0 {
		goto ay
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[61]))))
	ae = ad * 12
	L = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[62])))
	bC = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[63])))
	if uint32(bC) <= uint32(L) {
		x = aJ
		goto t
	}
	goto az
ab:
	y = r
	goto ac
ad:
	if g == 0 {
		goto e
	}
	aP = 4
	base.MemoryCopy(m, f+y+aP, n+aP, g)
	goto e
ah:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(n+e)+4)))
	o = base.F64_convert_i32_u(bK)
	goto ai
p:
	if base.F64_lt(o, float64(0)) != 0 {
		goto aB
	}
	aR = 2147483647
aC:
	if base.F64_ne(o, o) != 0 {
		goto aD
	}
	aS = aR
aE:
	b = aS
	goto aj
aB:
	aR = -2147483648
	goto aC
aD:
	aS = 0
	goto aE
q:
	if base.F64_eq(be, float64(0)) != 0 {
		goto aF
	}
	l = f + i
	bL = 37
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(bL)
	if 255 < b {
		goto aG
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(h+b>>4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l)+5)) = uint8(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(h+b&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(bN)
	B = e
	C = i + 3
	goto f
ak:
	ah = l4
	goto r
al:
	aV = 2147483647
	goto am
aF:
	if b&-2048 != 55296 {
		goto aH
	}
	if 56319 < uint32(b) {
		goto v
	}
	aW = e + 1
	if aW == d {
		goto v
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(n+e<<1+6))))
	if uint32((aX+8192)&65535) <= 64511 {
		goto aI
	}
	ai = b<<10 + aX + -56613888
	aZ = aW
aJ:
	O = ai
	z = int32(uint32(ai)>>18) | 240
	P = 1
	Q = aZ
	A = 3
g:
	aj = f + i
	bV = 37
	*(*uint8)(unsafe.Add(a, uint32(aj)+4)) = uint8(bV)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(h+z>>4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(aj)+5)) = uint8(bW)
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(h+z&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(aj)+6)) = uint8(bX)
	if P != 0 {
		goto aK
	}
	a5 = i + 3
aL:
	B = Q
	C = a5
	goto f
aG:
	bO = 117
	*(*uint8)(unsafe.Add(a, uint32(l)+5)) = uint8(bO)
	N = 15
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(h+int32(uint32(b)>>12)&N)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(bP)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(h+int32(uint32(b)>>8)&N)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l)+7)) = uint8(bQ)
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(h+int32(uint32(b)>>4)&N)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(h+b&N)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l)+9)) = uint8(bS)
	B = e
	C = i + 6
	goto f
aM:
	O = b
	z = int32(uint32(b)>>12) | 224
	P = 1
	Q = e
	A = 2
	goto g
aI:
	Fn10017(m, 47, 56976)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 47, 56976)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	if !(128 <= b) {
		O = b
		z = b
		P = 0
		Q = e
		A = 0
		goto g
	}
	if !(2047 < uint32(b)) {
		aY = 1
		O = b
		z = int32(uint32(b)>>6) | 192
		P = aY
		Q = e
		A = aY
		goto g
	}
	if uint32(b) <= 65535 {
		goto aM
	}
	ai = b
	aZ = e
	goto aJ
aK:
	R = i + 9
	ak = A*6 + -6
	a0 = A + 1
aN:
	al = f + R
	bY = 37
	*(*uint8)(unsafe.Add(a, uint32(al+-2))) = uint8(bY)
	a1 = -1
	a2 = int32(uint32(O) >> (uint(ak) % 32))
	a3 = 3
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(h+int32(uint32(a2)>>4)&a3)+12)))
	*(*uint8)(unsafe.Add(a, uint32(al+a1))) = uint8(bZ)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(h+a2&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(b0)
	a4 = a0 + a1
	if 1 < uint32(a4) {
		R = R + a3
		ak = ak + -6
		a0 = a4
		goto aN
	}
	a5 = R + -3
	goto aL
an:
	am = 2147483647
	goto ao
ap:
	ba = a8
	goto aq
}
func Fn9178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aD, b, aE, k, aF, n, d, aG, w, x, P, Q, R, u, E, S int32
	var T, F, o, aH, aI, U, V, W, X, Y, p, aJ, aK, aL, v, Z int32
	var aa, aM, h, ab, q, aN, aO, aP, aQ, ac, aR, ad, y, ae, aS, z int32
	var A, G, af, ag, ah, ai, H, aT, aU, aV, I, aW, aX, aj, j, aY int32
	var c, ak, J, aZ, a0, a1, al, a2, a3 int32
	var am, a4, a5, a6, an, K, l, ao, a7, a8, a9, ap, ba, bb, bc, aq int64
	var ar, bd, be, bf, bg, e, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br, L, as, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, r, bF, bG, s, B, at, au, f, av, t, aw, bH, ax, N, O float64
	var ay, az, C, i, bI, g, aA, aB, bJ, bK, aC, bL, D float64
	aD = m.G0
	b = aD - 288
	m.G0 = b
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE != 0 {
		goto x
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(l3))) = am
x:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(a4)
	if uint32(k+-92) <= 4294967283 {
		goto y
	}
	aF = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = n + base.I32_trunc_sat_f64_u(bE)
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(n+(aG-w)+-4)))
	if x < aF {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < P {
		o = P
		goto l
	}
	if 83 <= uint32(k) {
		goto z
	}
	u = 1
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if -1 < E {
		goto A
	}
	if x < w {
		goto k
	}
	r = base.F64_floor(base.F64_div(base.F64_convert_i32_s(x-w), base.F64_convert_i32_u(u)))
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto p
	}
	F = base.I32_trunc_sat_f64_s(r)
B:
	if -1 < F {
		o = F
		goto l
	}
k:
	Fn10017(m, 42, 52488)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 288
	return
n:
	D = float64(0)
	goto e
y:
	Fn10017(m, 42, 52456)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if o == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH != 1 {
		goto C
	}
	bF = *(*float64)(unsafe.Add(a, uint32(l3)))
	s = bF
D:
	B = float64(0)
	if base.F64_gt(s, B)|base.F64_lt(s, B) != 1 {
		f = B
		goto o
	}
	if base.F64_ne(base.F64_abs(s), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto E
	}
	f = s
o:
	av = base.F64_convert_i32_u(o)
	if base.F64_ge(f, av) != 0 {
		D = B
		goto e
	}
	if base.F64_ge(f, float64(0)) == 0 {
		goto F
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto G
	}
	p = base.I32_trunc_sat_f64_s(f)
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ-aK+n+-4)))
	if aL < 0 {
		goto H
	}
	if o <= p {
		goto n
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = k & 255
	Z = 67
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aa = base.I32_wrap_i64(an)
	h = p
I:
	if 80 < v {
		goto J
	}
	if v == Z {
		goto q
	}
	if base.B2i32(v == 72) == 0 {
		goto r
	}
	N = base.F64_convert_i32_s(h)
	if -1 < h {
		q = h
		goto K
	}
	if base.F64_gt(N, float64(0)) != 0 {
		goto L
	}
	ab = 0
M:
	q = ab
K:
	if 2147483646 < uint32(q) {
		goto s
	}
	if base.F64_ne(N, base.F64_convert_i32_u(q)) != 0 {
		goto s
	}
	O = float64(0)
	K = 0
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(aN) <= uint32(q) {
		g = O
		e = K
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aO) <= uint32(q) {
		g = O
		e = K
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int64)(unsafe.Add(a, uint32(n+aP+q<<3)))
	if l == 0 {
		g = O
		e = K
		goto a
	}
	if 18444492273895866367 < uint64(l) {
		goto N
	}
	g = base.F64_reinterpret_i64(l)
	e = 1
a:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	if e != 1 {
		goto O
	}
	if an != 1 {
		goto c
	}
	if base.F64_ne(g, aw) != 0 {
		goto c
	}
g:
	D = float64(1)
	goto e
z:
	if !(85 <= uint32(k)) {
		u = 2
		goto m
	}
	if !(87 <= uint32(k)) {
		u = 4
		goto m
	}
	if k == 90 {
		goto P
	}
	Q = 8
Q:
	if k == 89 {
		goto R
	}
	R = Q
S:
	u = R
	goto m
P:
	Q = 4
	goto Q
R:
	R = 2
	goto S
A:
	if x < E*u+w {
		goto k
	}
	o = E
	goto l
p:
	if base.F64_lt(r, float64(0)) != 0 {
		goto T
	}
	S = 2147483647
U:
	if base.F64_ne(r, r) != 0 {
		goto V
	}
	T = S
W:
	F = T
	goto B
T:
	S = -2147483648
	goto U
V:
	T = 0
	goto W
C:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	Fn9062(m, b+272, b+192)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		bG = *(*float64)(unsafe.Add(a, uint32(b)+272))
		s = bG
		goto D
	}
d:
	return
E:
	at = float64(0)
	au = base.F64_trunc(s)
	if base.F64_eq(au, at) != 0 {
		f = at
		goto o
	}
	f = au
	goto o
F:
	W = 0
	t = base.F64_add(f, av)
	if base.F64_gt(t, float64(0)) == W {
		p = W
		goto f
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto X
	}
	p = base.I32_trunc_sat_f64_s(t)
	goto f
G:
	if base.F64_lt(f, float64(0)) != 0 {
		goto Y
	}
	U = 2147483647
Z:
	if base.F64_ne(f, f) != 0 {
		goto aa
	}
	V = U
ab:
	p = V
	goto f
Y:
	U = -2147483648
	goto Z
aa:
	V = 0
	goto ab
X:
	if base.F64_lt(t, float64(0)) != 0 {
		goto ac
	}
	X = 2147483647
ad:
	if base.F64_ne(t, t) != 0 {
		goto ae
	}
	Y = X
af:
	p = Y
	goto f
ac:
	X = -2147483648
	goto ad
ae:
	Y = 0
	goto af
H:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bH = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aM|base.I32_trunc_sat_f64_u(bH) != 0 {
		goto ag
	}
	ax = float64(1)
ah:
	D = ax
	goto e
ag:
	ax = float64(0)
	goto ah
h:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+280))
	bI = *(*float64)(unsafe.Add(a, uint32(b)+272))
	g = bI
	e = bg
	goto a
r:
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_s(h)
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	Fn9290(m, b+272, b+112, b+96)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	goto h
ai:
	ay = base.F64_convert_i32_s(h)
	if -1 < h {
		y = h
		goto aj
	}
	if base.F64_gt(ay, float64(0)) != 0 {
		goto ak
	}
	ad = 0
al:
	y = ad
aj:
	az = float64(0)
	aq = 0
	if base.F64_ne(ay, base.F64_convert_i32_u(y)) != 0 {
		g = az
		e = aq
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae != -1 {
		H = ae
		goto t
	}
	C = float64(0)
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(n+(aS-z)+-4)))
	if A < 0 {
		i = C
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if -1 < G {
		goto am
	}
	if A < z {
		i = C
		goto i
	}
	af = A - z
	if 0 <= af {
		ag = af
		goto u
	}
	i = C
i:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto v
	}
	H = base.I32_trunc_sat_f64_s(i)
t:
	if uint32(H) <= uint32(y) {
		g = az
		e = aq
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(n+aT+y)+4)))
	g = base.F64_convert_i32_u(aU)
	e = 1
	goto a
s:
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = N
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	Fn9290(m, b+272, b+144, b+128)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto d
	}
	goto h
N:
	if l&4398046511104 == 0 {
		goto an
	}
	ac = b + 272
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	goto h
q:
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(h)
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a7
	Fn9060(m, b+272, b+176, b+160)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	goto h
J:
	if v == 81 {
		goto ai
	}
	if base.B2i32(v == 195) == 0 {
		goto r
	}
	goto q
L:
	ab = -1
	goto M
an:
	g = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	e = int64(uint64(l)>>43) & 255
	goto a
ak:
	ad = -1
	goto al
u:
	i = base.F64_convert_i32_u(ag)
	goto i
am:
	if A < G+z {
		i = C
		goto i
	}
	ag = G
	goto u
v:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ao
	}
	ah = 2147483647
ap:
	if base.F64_ne(i, i) != 0 {
		goto aq
	}
	ai = ah
ar:
	H = ai
	goto t
ao:
	ah = -2147483648
	goto ap
aq:
	ai = 0
	goto ar
c:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	aj = b + 208
	j = b + 16
	aY = m.G0
	c = aY - 112
	m.G0 = c
	aA = *(*float64)(unsafe.Add(a, uint32(j)))
	aB = *(*float64)(unsafe.Add(a, uint32(b)))
	as = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if as != 1 {
		goto as
	}
	if L != 1 {
		goto b
	}
	if base.F64_ne(aA, aB) != 0 {
		goto b
	}
j:
	aC = float64(1)
at:
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(aj))) = aC
	m.G0 = c + 112
	bL = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_ne(bL, float64(0)) != 0 {
		goto g
	}
	al = h + 1
	if o == al {
		goto n
	}
	h = al
	goto I
O:
	I = base.I32_wrap_i64(e)
	if I&-129 != 67 {
		goto au
	}
	if aa&-129 == Z {
		goto av
	}
au:
	if I != aa {
		goto c
	}
	if I != 4 {
		goto aw
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	aW = Fn10146(m, b+80, b+64)
	a = m.M
	if aW != 0 {
		goto c
	}
	goto g
aw:
	if base.I32_trunc_sat_f64_u(g) == base.I32_trunc_sat_f64_u(aw) {
		goto g
	}
	goto c
av:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	aX = Fn10130(m, b+48, b+32)
	a = m.M
	if aX == 0 {
		goto c
	}
	goto g
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a1 != 1 {
		goto w
	}
	bA = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bB
	Fn8715(m, c+96, c+16)
	a = m.M
	bJ = *(*float64)(unsafe.Add(a, uint32(c)+96))
	if base.F64_eq(bJ, float64(0)) != 0 {
		goto w
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bD
	Fn8715(m, c+96, c)
	a = m.M
	bK = *(*float64)(unsafe.Add(a, uint32(c)+96))
	if base.F64_ne(bK, float64(0)) != 0 {
		goto j
	}
w:
	aC = float64(0)
	goto at
as:
	ak = base.I32_wrap_i64(L)
	J = base.I32_wrap_i64(as)
	if J&-129 != 67 {
		goto ax
	}
	if ak&-129 == 67 {
		goto ay
	}
ax:
	if J != ak {
		goto b
	}
	if J != 4 {
		goto az
	}
	bs = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bv
	aZ = Fn10146(m, c+80, c+64)
	a = m.M
	if aZ == 0 {
		goto j
	}
	goto b
ay:
	bw = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bz
	a0 = Fn10130(m, c+48, c+32)
	a = m.M
	if a0 != 0 {
		goto j
	}
	goto b
az:
	if base.I32_trunc_sat_f64_u(aA) == base.I32_trunc_sat_f64_u(aB) {
		goto j
	}
	goto b
	goto b
}
func Fn9440(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, bC, bD, bE, ah, ai, aj, bF, bG, bH, ak, al, am, an, bI, ao int64
	var ap, aq, bJ, ar, t, bK, as, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var at, bU, au, bV, bW, bX, av, aw int64
	var bY, b, c, G, bZ, ax, H, ay, u, az, b0, aA, aB, I, J, b1 int32
	var aC, K, e, aD, aE, aF, f, k, aG, v, aH, b2, aI, l, L, b3 int32
	var aJ, b4, aK, aL, b5, aM, w, b6, N, O, x, aN, aO, b7, y, P int32
	var z, b8, aP, n, aQ, aR, b9, aS, aT, ca, aU, Q, cb, cc, aV, R int32
	var aW, aX, o, aY, cd, ce, S, T, U, cf, aZ, cg, p, ch, a0, a1 int32
	var V, a2, a3, a4, a5, g, ci, W, X, cj, a6, h, Y, a7, a8, A int32
	var B, Z, ck, a9, C, aa, i, cl, cm, cn, co, cp, q, ba, D, ab int32
	var cq, bb, bc, bd, be, cr, ac, bf, bg, bh, bi, bj, bk, bl, cs, bm int32
	var bn, bo, ad, ct, bp, bq, cu, br, bs, cv, d, bt, cw, cx, cy, bu int32
	var cz, E, ae, cA, cB, af, cC, cD, ag, cE, cF, bv, bw, bx, by, bz int32
	var cG, bA int32
	var cH, bB, cI, r, j, F, cJ float64
	s = 0
	bY = m.G0
	b = bY - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = s
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cH = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cH))))
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	Fn9295(m, b+336, b+240)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto c
	}
	ax = 3016
	H = *(*int32)(unsafe.Add(a, uint32(c)+3016))
	ay = H + ax
	if H < 4 {
		I = ax
		J = 374761393
		goto m
	}
	u = 3020
	az = 374761393
n:
	b0 = *(*int32)(unsafe.Add(a, uint32(c+u)))
	aA = base.I32_rotl(b0*-1028477379+az, int32(17)) * 668265263
	aB = u + 4
	if aB <= ay {
		u = aB
		az = aA
		goto n
	}
	I = u + 0
	J = aA
m:
	bB = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if I == ay {
		K = J
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+I)+4))
	aC = -1
	K = base.I32_rotl(b1&int32(int64(aC<<(uint(H<<3)%32))^int64(aC))*-1028477379+J, int32(17)) * 668265263
o:
	e = 0
	aD = base.I32_trunc_sat_f64_u(bB)
	if aD == e {
		d = e
		goto a
	}
	aE = (int32(uint32(K)>>15) ^ K) * -2048144777
	aF = (int32(uint32(aE)>>13) ^ aE) * -1028477379
	f = int32(uint32(aF)>>16) ^ aF
	k = c + aD
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	switch aG {
	case 0:
		goto p
	case 1:
		d = e
		goto a
	default:
	}
	V = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[70]))
	a3 = aG * 24
	a4 = a2 + a3
	a5 = c + a4
	g = int32(*(*uint16)(unsafe.Add(a, uint32(a5)+6)))
	if 11 < uint32(g) {
		goto q
	}
	if g == 0 {
		d = V
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	W = c + ci + 8
	X = 0
r:
	cj = *(*int32)(unsafe.Add(a, uint32(W)))
	if cj == f {
		goto s
	}
	a6 = X + 1
	if g != a6 {
		W = W + 12
		X = a6
		goto r
	}
	d = 0
a:
	if G == 0 {
		goto b
	}
	if d != 0 {
		goto b
	}
	if G < 1 {
		goto t
	}
	bt = G
	F = float64(0)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = F
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	bK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	Fn9422(m, b+320, b+112, b+96)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto c
	}
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = F
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	Fn9060(m, b+304, b+80, b+64)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto c
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	Fn9338(m, b+384, b+48, b+32, b+16, 4)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto c
	}
	bu = bt + -1
	if bu != 0 {
		bt = bu
		F = base.F64_add(F, float64(1))
		goto u
	}
t:
	at = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = at
	bU = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bU
	au = at & 4294967295
	if au == 7 {
		av = au
		goto v
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = bW
	Fn9295(m, b+384, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto c
	}
	bX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+392)))
	av = bX
v:
	if base.I32_wrap_i64(av) != 7 {
		goto b
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+384))
	E = c + base.I32_trunc_sat_f64_u(cJ)
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(E)+6)))
	if ae != 0 {
		goto w
	}
	cA = *(*int32)(unsafe.Add(a, uint32(E)))
	af = cA
x:
	if af < 1 {
		goto b
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[70]))
	ag = cC
y:
	if ae != 0 {
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bv = 20
	bw = c + cE
A:
	bx = *(*int32)(unsafe.Add(a, uint32(bw+bv*ag)))
	by = int32(uint32(bx)>>3) & 252
	bz = 1
	cG = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[71]))) = int32(int64(bz<<(uint(bx)%32)) | int64(cG))
	bA = ag + bz
	if af != bA {
		ag = bA
		goto y
	}
b:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	m.G0 = b + 400
	return
c:
	return
p:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bB
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aH&8 != 0 {
		goto B
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	aI = b2 * 20
	if aI < 1 {
		d = e
		goto a
	}
	l = v
C:
	L = c + l
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if b3 != f {
		goto D
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if aJ == 3016 {
		p = l
		goto d
	}
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(L+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_s(aJ)
	ai = 4658850669212467200
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	bF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bF
	b4 = Fn10130(m, b+176, b+160)
	a = m.M
	if b4 != 0 {
		p = l
		goto d
	}
D:
	aK = l + 20
	if aK < aI+v {
		l = aK
		goto C
	}
	d = e
	goto a
d:
	if p == 0 {
		d = e
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(k)+12))
	j = base.F64_add(base.F64_div(base.F64_convert_i32_s(p-ch), float64(20)), float64(1))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto f
	}
	d = base.I32_trunc_sat_f64_s(j)
	goto a
B:
	if aH&32 == 0 {
		goto E
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bH
	aL = b + 384
	b5 = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = *(*float64)(unsafe.Add(a, uint32(b+224)))
	w = aM + base.I32_trunc_sat_f64_u(cI)
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	N = aM + b6
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+19)))
	x = O & 31
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	aO = int32(1) << (uint(O) % 32)
	if aO < 16 {
		y = b5
		goto g
	}
	if 15 < uint32(x) {
		goto F
	}
	r = base.F64_convert_i32_u(int32(5) << (uint(x) % 32))
G:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto h
	}
	y = base.I32_trunc_sat_f64_s(r)
g:
	P = int32(int64(N) + int64(int32(20)<<(uint(O)%32)))
	if y == 0 {
		goto H
	}
	base.MemoryFill(m, P, int32(0), y)
H:
	if aN < 1 {
		goto I
	}
	z = 0
J:
	b8 = *(*int32)(unsafe.Add(a, uint32(N+z*20)))
	aP = b8
K:
	n = aP & int32(int64(int32(2)<<(uint(x)%32))+int64(int32(-1)))
	if aO < 32769 {
		goto L
	}
	aQ = 2
	aR = P + int32(uint32(n)>>(uint(aQ)%32))*20 + n<<(uint(aQ)%32)&12
	b9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if b9 != 0 {
		goto i
	}
	aS = z + 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	Q = aS
M:
	if Q != aN {
		z = Q
		goto J
	}
I:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(aL))) = ak
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = ak
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	cc = cb & 223
	*(*uint8)(unsafe.Add(a, uint32(w)+4)) = uint8(cc)
E:
	aV = c + v
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+19)))
	aW = int32(int64(aV) + int64(int32(20)<<(uint(R)%32)))
	aX = f
N:
	o = aX & int32(int64(int32(2)<<(uint(R)%32))+int64(int32(-1)))
	if int32(1)<<(uint(R)%32) < 32769 {
		goto O
	}
	aY = 2
	cd = *(*int32)(unsafe.Add(a, uint32(aW+int32(uint32(o)>>(uint(aY)%32))*20+o<<(uint(aY)%32)&12)))
	S = cd
P:
	if S == 0 {
		d = e
		goto a
	}
	T = v + -20 + S*20
	U = c + T
	cf = *(*int32)(unsafe.Add(a, uint32(U)))
	if cf != f {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if aZ == 3016 {
		p = T
		goto d
	}
	al = int64(*(*uint8)(unsafe.Add(a, uint32(U)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_s(aZ)
	am = 4658850669212467200
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	bI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bI
	cg = Fn10130(m, b+208, b+192)
	a = m.M
	if cg != 0 {
		p = T
		goto d
	}
Q:
	aX = o + 1
	goto N
h:
	b7 = Fn10005(m, r)
	a = m.M
	y = b7
	goto g
F:
	r = base.F64_convert_i32_s(int32(10) << (uint(x) % 32))
	goto G
R:
	aU = z + 1
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(aU)
	Q = aU
	goto M
i:
	aP = n + 1
	goto K
L:
	aT = P + n>>3*20 + n<<1&14
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if ca == 0 {
		goto R
	}
	goto i
O:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(aW+o>>3*20+o<<1&14))))
	S = ce
	goto P
f:
	if base.F64_lt(j, float64(0)) != 0 {
		goto S
	}
	a0 = 2147483647
T:
	if base.F64_ne(j, j) != 0 {
		goto U
	}
	a1 = a0
V:
	d = a1
	goto a
S:
	a0 = -2147483648
	goto T
U:
	a1 = 0
	goto V
j:
	cu = *(*int32)(unsafe.Add(a, uint32(c+bq+a3)+8))
	br = c + cu + bp*12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs == 3016 {
		goto b
	}
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(br+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_s(bs)
	ap = 4658850669212467200
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ao
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bJ
	cv = Fn10130(m, b+144, b+128)
	a = m.M
	if cv != 0 {
		goto b
	}
	d = V
	goto a
s:
	bp = X + 1
	bq = a2
	goto j
q:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = h + a4
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	A = 32
W:
	B = A << 1
	if A < g<<1 {
		A = B
		goto W
	}
	Z = A + -1
	if a7 != 0 {
		bf = a7
		goto X
	}
	if uint32(B) < 8193 {
		goto Y
	}
	ck = Fn10019(m, B, 0)
	a = m.M
	q = ck
e:
	ba = 2147483647
	if uint32(q) < uint32(ba) {
		goto Z
	}
	D = ba
aa:
	if g < 1 {
		goto ab
	}
	ab = 0
ac:
	cq = *(*int32)(unsafe.Add(a, uint32(h+a8+8+ab*12)))
	bb = cq
ad:
	bc = bb & Z
	bd = 1
	be = h + D + bc<<(uint(bd)%32)
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if cr != 0 {
		bb = bc + bd
		goto ad
	}
	ac = ab + 1
	*(*uint16)(unsafe.Add(a, uint32(be))) = uint16(ac)
	if ac < g {
		ab = ac
		goto ac
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = D
	bf = D
X:
	bg = h + bf
	bh = f & Z
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bg+bh<<1))))
	if bi == 0 {
		goto k
	}
	bj = bi
	bk = bh
ae:
	bl = bj & 65535
	cs = *(*int32)(unsafe.Add(a, uint32(h+a8+-4+bl*12)))
	if cs == f {
		goto af
	}
	bm = 1
	bn = (bk + bm) & Z
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bg+bn<<(uint(bm)%32)))))
	if bo == 0 {
		goto k
	}
	bj = bo
	bk = bn
	goto ae
l:
	if ad == 0 {
		d = V
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, _consts[70]))
	bp = ad
	bq = ct
	goto j
Y:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>3))+uint32(_consts[60]))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<1)+uint32(_consts[61]))))
	aa = a9 * 12
	i = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[62])))
	cl = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[63])))
	if uint32(cl) <= uint32(i) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[62]))) = i + C
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[64]))
	co = 254
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(i)>>4)))) = uint8(co)
	if C == cm {
		q = i
		goto e
	}
	base.MemoryFill(m, h+i, int32(0), C)
	q = i
	goto e
ag:
	cp = Fn10019(m, C, 0)
	a = m.M
	q = cp
	goto e
Z:
	D = q
	goto aa
k:
	ad = 0
	goto l
af:
	ad = bl
	goto l
w:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	af = cB
	goto x
z:
	cF = *(*int32)(unsafe.Add(a, uint32(c+cD+ae*24)+8))
	bv = 12
	bw = c + cF + 8
	goto A
}
func Fn9461(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c8, e, b, al, R, a1, c9, S, T, C, a2, a3, D, am, a4, a5 int32
	var an, a6, a7, a8, n, U, a9, ba, da, t, E, db, dc, dd, ao, de int32
	var bb, ap, V, df, dg, bc, dh, di, dj, dk, bd, be, aq, W, dl, dm int32
	var dn, bf, do, u, F, dp, dq, dr, ar, ds, bg, as, X, dt, du, bh int32
	var dv, dw, dx, dy, p, q, dz, f, bi, bj, bk, bl, dA, dB, dC, bm int32
	var bn, dD, dE, dF, bo, bp, at, h, Y, bq, br, bs, bt, bu, Z, au int32
	var bv, dG, bw, bx, by, av, bz, aw, ax, ay, bA, bB, bC, bD, az, aA int32
	var aB, bE, bF, bG, bH, bI, bJ, dH, g, bK, bL, bM, bN, dI, dJ, dK int32
	var bO, bP, dL, dM, dN, bQ, bR, aC, i, aa, bS, bT, bU, bV, bW, ab int32
	var aD, r, bX, bY, bZ, b0, aE, b1, G, b2, k, aF, o, c, s, dO int32
	var dP, d, b3, b4, b5, b6, b7, b8, aG, aH, b9, ca, cb, cc, aI, cd int32
	var H, aJ, dQ, aK, dR, ce, dS, cf, cg, ch, ci, cj, dT, dU, ck, I int32
	var v, cl, cm, cn, co, cp, cq, dV, w, J, dW, dX, dY, aL, dZ, cr int32
	var aM, ac, d0, d1, cs, d2, d3, d4, d5, ct, cu, aN, ad, d6, d7, d8 int32
	var cv, d9, x, K, ea, eb, ec, aO, ed, cw, aP, ae, ee, ef, cx, eg int32
	var eh, ei, ej, af, aQ, cy, cz, cA, cB, cC, cD, cE, ek, aR, cF, aS int32
	var cG, aT, el, aU, aV, aW, cH, cI, cJ, cK, cL, aX, cM, cN, cO, cP int32
	var cQ, cR, cS, em, en, y, z, L, cT, aY, cU, cV int32
	var eo, ag, A, l, aZ, N, ah, O, P, ai, Q, j, ep, eq, a0, er float64
	var B, cW, cX float64
	var cY, es, et, cZ, eu, ev, ew, ex, c0, ey, ez, aj, c1, c2, eA, ak int64
	var c3, c4, eB, eC, eD, eE, eF, c5, eG, eH, eI, eJ, c6, eK, eL, c7 int64
	var eM int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = dc, dh, dk, dq, dv, dy, dR, dS, dX, d2, d5, eb, eg, ej
	c8 = m.G0
	e = c8 - 64
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	eo = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = base.I32_trunc_sat_f64_u(eo)
	R = b + al
	a1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if a1 != -1 {
		n = a1
		goto j
	}
	ag = float64(0)
	c9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	T = *(*int32)(unsafe.Add(a, uint32(b+(c9-S)+-4)))
	if T < 0 {
		l = ag
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= C {
		goto A
	}
	D = 1
e:
	am = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if -1 < am {
		goto B
	}
	if T < S {
		l = ag
		goto c
	}
	A = base.F64_floor(base.F64_div(base.F64_convert_i32_s(T-S), base.F64_convert_i32_u(D)))
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto k
	}
	an = base.I32_trunc_sat_f64_s(A)
C:
	if an < 0 {
		l = ag
		goto c
	}
	a6 = an
D:
	l = base.F64_convert_i32_u(a6)
c:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto l
	}
	n = base.I32_trunc_sat_f64_s(l)
j:
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	U = n << 1
	a9 = U + 6
	if uint32(a9) < 8193 {
		goto E
	}
	ba = 67
	da = m.G0
	t = da - 32
	m.G0 = t
	E = a9
m:
	db = *(*int32)(unsafe.Add(a, _consts[59]))
	if db != 0 {
		goto F
	}
	Fn10023(m)
	a = m.M
	goto m
A:
	if !(85 <= uint32(C)) {
		D = 2
		goto e
	}
	if !(87 <= uint32(C)) {
		D = 4
		goto e
	}
	if C == 90 {
		goto G
	}
	a2 = 8
H:
	if C == 89 {
		goto I
	}
	a3 = a2
J:
	D = a3
	goto e
G:
	a2 = 4
	goto H
I:
	a3 = 2
	goto J
k:
	if base.F64_lt(A, float64(0)) != 0 {
		goto K
	}
	a4 = 2147483647
L:
	if base.F64_ne(A, A) != 0 {
		goto M
	}
	a5 = a4
N:
	an = a5
	goto C
B:
	if am*D+S <= T {
		a6 = am
		goto D
	}
	l = ag
	goto c
K:
	a4 = -2147483648
	goto L
M:
	a5 = 0
	goto N
l:
	if base.F64_lt(l, float64(0)) != 0 {
		goto O
	}
	a7 = 2147483647
P:
	if base.F64_ne(l, l) != 0 {
		goto Q
	}
	a8 = a7
R:
	n = a8
	goto j
O:
	a7 = -2147483648
	goto P
Q:
	a8 = 0
	goto R
f:
	if uint32(al) < 2147483647 {
		goto S
	}
	q = 2147483647
T:
	aZ = base.F64_convert_i32_u(p)
	if cY == 67 {
		goto U
	}
	dz = m.G0
	f = dz - 64
	m.G0 = f
	if l2 != 0 {
		goto V
	}
	bi = 35129976
W:
	aj = *(*int64)(unsafe.Add(a, uint32(bi)))
	if l2 != 0 {
		goto X
	}
	bj = 35129968
Y:
	N = *(*float64)(unsafe.Add(a, uint32(bj)))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = N
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = c1
	c2 = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = c2
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = c2
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = c1
	eA = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = eA
	bk = Fn10151(m, f+16, f)
	a = m.M
	if bk != 2 {
		bm = bk
		goto Z
	}
	if base.I32_wrap_i64(aj) == 2 {
		O = N
		goto a
	}
	if aj&4294967167 != 67 {
		O = N
		goto a
	}
	bl = base.I32_trunc_sat_f64_u(N)
	if bl == 0 {
		goto aa
	}
	dA = 0
	dB = *(*int32)(unsafe.Add(a, _consts[0]))
	dC = *(*int32)(unsafe.Add(a, uint32(dB+bl)))
	bm = base.B2i32(dC == dA)
Z:
	if bm == 0 {
		O = N
		goto a
	}
aa:
	if l2 != 0 {
		goto ab
	}
	bn = 3
ac:
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[0]))
	dF = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	bo = Fn10049(m, dF, dD)
	a = m.M
	bp = 2147483647
	if uint32(bo) < uint32(bp) {
		goto ad
	}
	at = bp
ae:
	h = 0
	Y = dE + at
af:
	if 127 < uint32(h) {
		goto ag
	}
	if l2 != 0 {
		goto ah
	}
	if uint32(h+-65) < 26 {
		goto ai
	}
	bq = h
aj:
	bu = bq
ak:
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(bu)
al:
	h = h + 1
	Y = Y + 2
	goto af
E:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+13)>>3))+uint32(_consts[60]))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[61]))))
	aq = bd * 12
	W = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[62])))
	dl = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[63])))
	if uint32(dl) <= uint32(W) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[62]))) = W + be
	dm = *(*int32)(unsafe.Add(a, _consts[64]))
	dn = 67
	*(*uint8)(unsafe.Add(a, uint32(dm+int32(uint32(W)>>4)))) = uint8(dn)
	p = W
	goto f
an:
	p = bc
	goto f
ao:
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = di
	*(*int32)(unsafe.Add(a, uint32(t))) = E
	ev = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(ev) >> 20)
	dj = *(*int32)(unsafe.Add(a, _consts[67]))
	dk = Fn9991(m, dj, 33555012, t)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = t + 32
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[62]))) = V + bb
	dg = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(V)>>4)))) = uint8(ba)
	bc = V
	goto n
F:
	dc = 0
	es = *(*int64)(unsafe.Add(a, _consts[68]))
	et = *(*int64)(unsafe.Add(a, _consts[69]))
	cZ = es + et
	eu = Fn10050(m)
	a = m.M
	if cZ < eu {
		goto aq
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn10051(m, cZ)
	a = m.M
aq:
	if !(uint32(E) < 8193) {
		dd = Fn10052(m, E, ba)
		a = m.M
		bc = dd
		goto n
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+7)>>3))+uint32(_consts[60]))))
	de = Fn10048(m, ao)
	a = m.M
	if de == 0 {
		goto ao
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[61]))))
	ap = ao * 12
	V = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[62])))
	df = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[63])))
	if uint32(df) <= uint32(V) {
		E = bb
		goto m
	}
	goto ap
am:
	bf = 67
	do = m.G0
	u = do - 32
	m.G0 = u
	F = be
o:
	dp = *(*int32)(unsafe.Add(a, _consts[59]))
	if dp != 0 {
		goto ar
	}
	Fn10023(m)
	a = m.M
	goto o
as:
	p = bh
	goto f
at:
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = dw
	*(*int32)(unsafe.Add(a, uint32(u))) = F
	ez = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(ez) >> 20)
	dx = *(*int32)(unsafe.Add(a, _consts[67]))
	dy = Fn9991(m, dx, 33555012, u)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = u + 32
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[62]))) = X + bg
	du = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*uint8)(unsafe.Add(a, uint32(du+int32(uint32(X)>>4)))) = uint8(bf)
	bh = X
	goto p
ar:
	dq = 0
	ew = *(*int64)(unsafe.Add(a, _consts[68]))
	ex = *(*int64)(unsafe.Add(a, _consts[69]))
	c0 = ew + ex
	ey = Fn10050(m)
	a = m.M
	if c0 < ey {
		goto av
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn10051(m, c0)
	a = m.M
av:
	if !(uint32(F) < 8193) {
		dr = Fn10052(m, F, bf)
		a = m.M
		bh = dr
		goto p
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+7)>>3))+uint32(_consts[60]))))
	ds = Fn10048(m, ar)
	a = m.M
	if ds == 0 {
		goto at
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[61]))))
	as = ar * 12
	X = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[62])))
	dt = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[63])))
	if uint32(dt) <= uint32(X) {
		F = bg
		goto o
	}
	goto au
S:
	q = al
	goto T
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = cX
	m.G0 = e + 64
	return
r:
	if n <= G {
		cW = aZ
		cU = G
		goto aw
	}
	if l2 != 0 {
		goto ax
	}
	k = 3
ay:
	aF = b + q
	o = G
	j = aZ
	c = G
	s = n
az:
	if cY != 67 {
		goto aA
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(aF+o<<1)+4)))
	d = dO
aB:
	if 127 < uint32(d) {
		goto aC
	}
	if l2 == 0 {
		goto aD
	}
	if uint32(d+-97) < 26 {
		goto aE
	}
	b3 = d
aF:
	b5 = b3
aG:
	b6 = 1
	*(*uint16)(unsafe.Add(a, uint32(b+base.I32_trunc_sat_f64_u(j)+c<<(uint(b6)%32))+4)) = uint16(b5)
	b7 = c + b6
	if b7 < c {
		goto aH
	}
	b8 = b7
aI:
	y = o
	B = j
	z = b8
	L = s
d:
	cT = y + 1
	if cT < y {
		goto aJ
	}
	aY = cT
aK:
	if aY < n {
		o = aY
		j = B
		c = z
		s = L
		goto az
	}
	cW = B
	cU = z
aw:
	cV = base.I32_trunc_sat_f64_u(cW)
	*(*int32)(unsafe.Add(a, uint32(b+cV))) = cU
	cX = base.F64_convert_i32_u(cV)
	goto q
U:
	if U < 1 {
		goto s
	}
	Z = U + q
	au = q
	bv = 0
aL:
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(b+4+au))))
	bw = bv | dG
	bx = au + 2
	if bx < Z {
		au = bx
		bv = bw
		goto aL
	}
	if 127 < bw {
		goto aM
	}
	by = 2147483647
	if uint32(p) < uint32(by) {
		goto aN
	}
	av = by
aO:
	if l2 == 0 {
		goto aP
	}
	bz = b + 4
	aw = bz + av
	ax = q
aQ:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(bz+ax))))
	if uint32((ay+-97)&65535) < 26 {
		goto aR
	}
	bA = ay
aS:
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(bA)
	bB = 2
	bC = ax + bB
	if bC < Z {
		aw = aw + bB
		ax = bC
		goto aQ
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+p))) = n
	cX = aZ
	goto q
aT:
	G = 0
	b2 = base.I32_trunc_sat_f64_u(O)
	goto r
V:
	bi = 35129960
	goto W
X:
	bj = 35129952
	goto Y
a:
	m.G0 = f + 64
	goto aT
ab:
	bn = 2
	goto ac
ad:
	at = bo
	goto ae
ag:
	bs = Fn9463(m, bn, h)
	a = m.M
	if 1114111 < bs {
		goto aU
	}
	bt = bs
aV:
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(bt)
	if h != 1535 {
		goto al
	}
	ah = base.F64_convert_i32_u(at)
	if l2 == 0 {
		goto aW
	}
	*(*int64)(unsafe.Add(a, _consts[73])) = 195
	*(*float64)(unsafe.Add(a, _consts[74])) = ah
	O = ah
	goto a
ah:
	if uint32(h+-97) < 26 {
		goto aX
	}
	br = h
aY:
	bu = br
	goto ak
ai:
	bq = h + 32
	goto aj
aX:
	br = h + -32
	goto aY
aU:
	bt = 0
	goto aV
aW:
	*(*int64)(unsafe.Add(a, _consts[75])) = 195
	*(*float64)(unsafe.Add(a, _consts[76])) = ah
	O = ah
	goto a
aM:
	bH = b + 4
	bI = 2147483647
	if uint32(p) < uint32(bI) {
		goto aZ
	}
	bJ = bI
a0:
	dH = m.G0
	g = dH - 64
	m.G0 = g
	if l2 != 0 {
		goto a1
	}
	bK = 35129976
a2:
	ak = *(*int64)(unsafe.Add(a, uint32(bK)))
	if l2 != 0 {
		goto a3
	}
	bL = 35129968
a4:
	P = *(*float64)(unsafe.Add(a, uint32(bL)))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = P
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = c3
	c4 = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = c4
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = c4
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = c3
	eB = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eB
	bM = Fn10151(m, g+16, g)
	a = m.M
	if bM != 2 {
		bO = bM
		goto a5
	}
	if base.I32_wrap_i64(ak) == 2 {
		Q = P
		goto b
	}
	if ak&4294967167 != 67 {
		Q = P
		goto b
	}
	bN = base.I32_trunc_sat_f64_u(P)
	if bN == 0 {
		goto a6
	}
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[0]))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+bN)))
	bO = base.B2i32(dK == dI)
a5:
	if bO == 0 {
		Q = P
		goto b
	}
a6:
	if l2 != 0 {
		goto a7
	}
	bP = 3
a8:
	dL = 0
	dM = *(*int32)(unsafe.Add(a, _consts[0]))
	dN = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	bQ = Fn10049(m, dN, dL)
	a = m.M
	bR = 2147483647
	if uint32(bQ) < uint32(bR) {
		goto a9
	}
	aC = bR
ba:
	i = 0
	aa = dM + aC
bb:
	if 127 < uint32(i) {
		goto bc
	}
	if l2 != 0 {
		goto bd
	}
	if uint32(i+-65) < 26 {
		goto be
	}
	bS = i
bf:
	bW = bS
bg:
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(bW)
bh:
	i = i + 1
	aa = aa + 2
	goto bb
aN:
	av = p
	goto aO
aP:
	bD = b + 4
	az = bD + av
	aA = q
bi:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(bD+aA))))
	if uint32((aB+-65)&65535) < 26 {
		goto bj
	}
	bE = aB
bk:
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(bE)
	bF = 2
	bG = aA + bF
	if bG < Z {
		az = az + bF
		aA = bG
		goto bi
	}
	goto s
aR:
	bA = ay + -32
	goto aS
bj:
	bE = aB | 32
	goto bk
aZ:
	bJ = p
	goto a0
bl:
	ab = q
	aD = bH + bJ
bm:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(bH+ab))))
	if 127 < uint32(r) {
		b1 = ab
		goto bn
	}
	if l2 == 0 {
		goto bo
	}
	if uint32((r+-97)&65535) < 26 {
		goto bp
	}
	bX = r
bq:
	bZ = bX
br:
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(bZ)
	b0 = 2
	aE = ab + b0
	if aE < Z {
		ab = aE
		aD = aD + b0
		goto bm
	}
	b1 = aE
bn:
	G = (b1 - q) >> 1
	b2 = base.I32_trunc_sat_f64_u(Q)
	goto r
a1:
	bK = 35129960
	goto a2
a3:
	bL = 35129952
	goto a4
b:
	m.G0 = g + 64
	goto bl
a7:
	bP = 2
	goto a8
a9:
	aC = bQ
	goto ba
bc:
	bU = Fn9463(m, bP, i)
	a = m.M
	if 1114111 < bU {
		goto bs
	}
	bV = bU
bt:
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(bV)
	if i != 1535 {
		goto bh
	}
	ai = base.F64_convert_i32_u(aC)
	if l2 == 0 {
		goto bu
	}
	*(*int64)(unsafe.Add(a, _consts[73])) = 195
	*(*float64)(unsafe.Add(a, _consts[74])) = ai
	Q = ai
	goto b
bd:
	if uint32(i+-97) < 26 {
		goto bv
	}
	bT = i
bw:
	bW = bT
	goto bg
be:
	bS = i + 32
	goto bf
bv:
	bT = i + -32
	goto bw
bs:
	bV = 0
	goto bt
bu:
	*(*int64)(unsafe.Add(a, _consts[75])) = 195
	*(*float64)(unsafe.Add(a, _consts[76])) = ai
	Q = ai
	goto b
bo:
	if uint32((r+-65)&65535) < 26 {
		goto bx
	}
	bY = r
by:
	bZ = bY
	goto br
bp:
	bX = r + -32
	goto bq
bx:
	bY = r | 32
	goto by
ax:
	k = 2
	goto ay
aA:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aF+o)+4)))
	d = dP
	goto aB
aC:
	if 1535 < uint32(d) {
		goto bz
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(b+b2+d<<1))))
	if l2 != 0 {
		goto t
	}
	if d != 931 {
		goto t
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = eD
	Fn9462(m, e+48, e+16, o)
	a = m.M
	ep = *(*float64)(unsafe.Add(a, uint32(e)+48))
	if base.F64_ne(ep, float64(0)) != 0 {
		b9 = 962
		goto bA
	}
t:
	if aG != 0 {
		goto bB
	}
	aH = 1114112
bC:
	if 1535 < uint32(aH) {
		ck = d
		I = o
		v = aH
		goto u
	}
	b9 = aG
bA:
	ca = 1
	*(*uint16)(unsafe.Add(a, uint32(b+base.I32_trunc_sat_f64_u(j)+c<<(uint(ca)%32))+4)) = uint16(b9)
	cb = c + ca
	if cb < c {
		goto bD
	}
	cc = cb
bE:
	y = o
	B = j
	z = cc
	L = s
	goto d
aD:
	if uint32(d+-65) < 26 {
		goto bF
	}
	b4 = d
bG:
	b5 = b4
	goto aG
aE:
	b3 = d + -32
	goto aF
bF:
	b4 = d | 32
	goto bG
aH:
	b8 = 2147483647
	goto aI
bH:
	cS = b + base.I32_trunc_sat_f64_u(j) + c<<1
	em = v&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(cS)+6)) = uint16(em)
	en = int32(uint32(v+67043328)>>10) + -10240
	*(*uint16)(unsafe.Add(a, uint32(cS)+4)) = uint16(en)
	y = I
	B = j
	z = c + 2
	L = s
	goto d
v:
	cP = 1
	*(*uint16)(unsafe.Add(a, uint32(b+base.I32_trunc_sat_f64_u(j)+c<<(uint(cP)%32))+4)) = uint16(cN)
	cQ = c + cP
	if cQ < c {
		goto bI
	}
	cR = cQ
bJ:
	y = cO
	B = j
	z = cR
	L = s
	goto d
u:
	if v < 1114112 {
		goto bK
	}
	cl = n + (I ^ -1)
	cm = c + 3
	if s < cl+cm {
		goto bL
	}
	a0 = j
	cz = c << 1
	cA = s
bM:
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(l2)
	c7 = 1
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = c7
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = c7
	eM = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = eM
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	er = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(er, float64(0)) != 0 {
		goto bN
	}
	cD = 25608
bO:
	cE = cC + cD
	ek = *(*int32)(unsafe.Add(a, uint32(cE)))
	aR = ek >> 2
	if aR < 1 {
		aX = cB
		goto g
	}
	cF = cE + 4
	aS = cF + aR<<1
	cG = aR
	aT = cF
bP:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if ck != el {
		goto bQ
	}
	aU = aS
	aV = 0
	aW = cC + (cz + base.I32_trunc_sat_f64_u(a0) + 4)
bR:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if cH != 0 {
		goto bS
	}
	cM = aV
bT:
	y = I
	B = a0
	z = cM + c
	L = cA
	goto d
bz:
	aI = o + 1
	if n <= aI {
		goto h
	}
	if d&64512 != 55296 {
		goto h
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(aF+aI<<1)+4)))
	if cd&64512 != 56320 {
		goto h
	}
	H = d<<10 + cd + -56613888
	aJ = aI
bU:
	if H&-2048 != 55296 {
		goto bV
	}
	cN = H
	cO = aJ
	goto v
bB:
	aH = aG
	goto bC
bD:
	cc = 2147483647
	goto bE
h:
	H = d
	aJ = o
	goto bU
bV:
	dQ = m.G0
	aK = dQ - 16
	m.G0 = aK
	Fn8850(m, aK, k)
	a = m.M
	dR = base.B2i32(k == 2)
	if k == 2 {
		goto bW
	}
	ce = 35130032
bX:
	dS = base.B2i32(k == 1)
	if k == 1 {
		goto bY
	}
	cf = ce
bZ:
	if k != 0 {
		goto b0
	}
	cg = 35129984
b1:
	eq = *(*float64)(unsafe.Add(a, uint32(cg)))
	if k == 2 {
		goto b2
	}
	ch = 35132244
b3:
	if k == 1 {
		goto b4
	}
	ci = ch
b5:
	if k != 0 {
		goto b6
	}
	cj = 35132232
b7:
	dT = *(*int32)(unsafe.Add(a, uint32(cj)))
	dU = Fn9483(m, base.I32_trunc_sat_f64_u(eq), dT, H)
	a = m.M
	m.G0 = aK + 16
	ck = H
	I = aJ
	v = dU
	goto u
bW:
	ce = 35130016
	goto bX
bY:
	cf = 35130000
	goto bZ
b0:
	cg = cf
	goto b1
b2:
	ch = 35132240
	goto b3
b4:
	ci = 35132236
	goto b5
b6:
	cj = ci
	goto b7
bK:
	if 65536 <= v {
		goto bH
	}
	cN = v
	cO = I
	goto v
bL:
	cn = cl*3 + cm
	co = cn << 1
	cp = co + 6
	if uint32(cp) < 8193 {
		goto b8
	}
	cq = 67
	dV = m.G0
	w = dV - 32
	m.G0 = w
	J = cp
w:
	dW = *(*int32)(unsafe.Add(a, _consts[59]))
	if dW != 0 {
		goto b9
	}
	Fn10023(m)
	a = m.M
	goto w
i:
	aQ = c << 1
	if aQ == 0 {
		goto ca
	}
	cy = 4
	base.MemoryCopy(m, b+af+cy, b+base.I32_trunc_sat_f64_u(j)+cy, aQ)
ca:
	a0 = base.F64_convert_i32_u(af)
	cz = aQ
	cA = cn
	goto bM
b8:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(co+13)>>3))+uint32(_consts[60]))))
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(ct<<1)+uint32(_consts[61]))))
	aN = ct * 12
	ad = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[62])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[63])))
	if uint32(d6) <= uint32(ad) {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[62]))) = ad + cu
	d7 = *(*int32)(unsafe.Add(a, _consts[64]))
	d8 = 67
	*(*uint8)(unsafe.Add(a, uint32(d7+int32(uint32(ad)>>4)))) = uint8(d8)
	af = ad
	goto i
cc:
	af = cs
	goto i
cd:
	d2 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = d3
	*(*int32)(unsafe.Add(a, uint32(w))) = J
	eH = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(eH) >> 20)
	d4 = *(*int32)(unsafe.Add(a, _consts[67]))
	d5 = Fn9991(m, d4, 33555012, w)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.G0 = w + 32
	goto cc
ce:
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[62]))) = ac + cr
	d1 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*uint8)(unsafe.Add(a, uint32(d1+int32(uint32(ac)>>4)))) = uint8(cq)
	cs = ac
	goto x
b9:
	dX = 0
	eE = *(*int64)(unsafe.Add(a, _consts[68]))
	eF = *(*int64)(unsafe.Add(a, _consts[69]))
	c5 = eE + eF
	eG = Fn10050(m)
	a = m.M
	if c5 < eG {
		goto cf
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn10051(m, c5)
	a = m.M
cf:
	if !(uint32(J) < 8193) {
		dY = Fn10052(m, J, cq)
		a = m.M
		cs = dY
		goto x
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[60]))))
	dZ = Fn10048(m, aL)
	a = m.M
	if dZ == 0 {
		goto cd
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[61]))))
	aM = aL * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[62])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[63])))
	if uint32(d0) <= uint32(ac) {
		J = cr
		goto w
	}
	goto ce
cb:
	cv = 67
	d9 = m.G0
	x = d9 - 32
	m.G0 = x
	K = cu
y:
	ea = *(*int32)(unsafe.Add(a, _consts[59]))
	if ea != 0 {
		goto cg
	}
	Fn10023(m)
	a = m.M
	goto y
ch:
	af = cx
	goto i
ci:
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = eh
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	eL = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(eL) >> 20)
	ei = *(*int32)(unsafe.Add(a, _consts[67]))
	ej = Fn9991(m, ei, 33555012, x)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.G0 = x + 32
	goto ch
cj:
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[62]))) = ae + cw
	ef = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*uint8)(unsafe.Add(a, uint32(ef+int32(uint32(ae)>>4)))) = uint8(cv)
	cx = ae
	goto z
cg:
	eb = 0
	eI = *(*int64)(unsafe.Add(a, _consts[68]))
	eJ = *(*int64)(unsafe.Add(a, _consts[69]))
	c6 = eI + eJ
	eK = Fn10050(m)
	a = m.M
	if c6 < eK {
		goto ck
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn10051(m, c6)
	a = m.M
ck:
	if !(uint32(K) < 8193) {
		ec = Fn10052(m, K, cv)
		a = m.M
		cx = ec
		goto z
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[60]))))
	ed = Fn10048(m, aO)
	a = m.M
	if ed == 0 {
		goto ci
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[61]))))
	aP = aO * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[62])))
	ee = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[63])))
	if uint32(ee) <= uint32(ae) {
		K = cw
		goto y
	}
	goto cj
g:
	cM = aX
	goto bT
bN:
	cD = 24784
	goto bO
cl:
	aX = cB
	goto g
bQ:
	cL = cG + -1
	if cL != 0 {
		aS = aS + 6
		cG = cL
		aT = aT + 2
		goto bP
	}
	goto cl
bS:
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(cH)
	cI = 2
	cJ = 3
	cK = aV + 1
	if cK != cJ {
		aU = aU + cI
		aV = cK
		aW = aW + cI
		goto bR
	}
	aX = cJ
	goto g
bI:
	cR = 2147483647
	goto bJ
aJ:
	aY = 2147483647
	goto aK
}
func Fn9892(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, h, v, w, x, y, z, A, B, C, D, E, F int32
	var G, H, I, J, K, L, N, O, P int32
	var c, Q, R, S, T, U, V, W, X, Y, Z, i, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak, al, j, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, d, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, k, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, e int64
	var aW, aX, aY, aZ, a0, a1, f, a2, a3, a4, a5, a6, a7, g, a8, a9 int64
	var ba, bb, bc, bd int64
	var l, n, o, p, be, q, r float64
	s = m.G0
	b = s - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+800)) < 131073 {
		goto f
	}
	Fn8678(m, b+800)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch h + -11 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if h == 72 {
		goto m
	}
	if h == 81 {
		goto n
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	Fn10157(m, b+736, b+48, 1236544, 6359216)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 2848
	return
a:
	return
g:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
	goto b
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	Fn8950(m, b+784, b+96, b+80, b+64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
h:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto b
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	Fn8893(m, b+784, b+240, b+224, b+208)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
n:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aL
	Fn8778(m, b+624, b+592)
	a = m.M
	k = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(k+-1) {
		goto o
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+624))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto e
	}
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	Fn9503(m, b+752, b+496, b+480, b+464)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
p:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	goto b
m:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	be = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(be))+12))
	if F == D {
		goto q
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ax
	Fn10157(m, b+768, b+448, 1236544, 6353096)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aD
	Fn9870(m, b+784, b+432, b+416, b+400)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
r:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	goto b
l:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn8778(m, b+672, b+336)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(j+-1) {
		goto s
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+672))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto j
	}
	goto d
k:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	Fn8778(m, b+704, b+192)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(i+-1) {
		goto t
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+704))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) != 1 {
		goto c
	}
u:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	Fn10157(m, b+768, b+160, 1236544, 6352952)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	Fn9870(m, b+784, b+144, b+128, b+112)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
t:
	if i == 0 {
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	x = Fn10003(m, b+176)
	a = m.M
	if x == 0 {
		goto c
	}
	goto u
j:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	Fn10157(m, b+768, b+304, 1236544, 6353024)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	Fn9870(m, b+784, b+288, b+272, b+256)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
s:
	if j == 0 {
		goto d
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	A = Fn10003(m, b+320)
	a = m.M
	if A == 0 {
		goto d
	}
	goto j
q:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	Fn9190(m, b+784, b+384, b+368, b+352)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto r
e:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aP
	Fn10157(m, b+720, b+560, 1236544, 6359144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aV
	Fn9870(m, b+752, b+544, b+528, b+512)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto p
o:
	if k == 0 {
		goto i
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aN
	J = Fn10003(m, b+576)
	a = m.M
	if J == 0 {
		goto i
	}
	goto e
	goto e
}
func Fn10112(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, D, E, F, G, c, b, H, f, n, I, g, J, o, p int32
	var K, L, q, N, r, s, O, P, Q, t, R, S, h, T, U, V int32
	var i, W, X, u, Y, Z, aa, ab, v, ac, w, x, ad, ae int32
	var d float64
	var j, y, z, A, af, e, B, ag, C, ah, ai, aj, ak, al int64
	_ = F
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = k + l0
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(l1) < uint32(E) {
		c = k
		goto g
	}
	F = Fn10111(m, l0, l1+1)
	a = m.M
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	c = G
g:
	if uint32(l1) < uint32(D) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+l0))) = l1 + 1
h:
	b = *(*int32)(unsafe.Add(a, uint32(c+l0)+4))
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	y = j + -1
	if 3 < uint64(y) {
		goto c
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto i
	}
	z = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(z) {
		goto j
	}
	A = z
k:
	f = c
	e = A
e:
	n = l1 << 3
	if e == 0 {
		goto l
	}
	B = e
m:
	*(*int64)(unsafe.Add(a, uint32(f+b+n))) = B
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto a
	}
	if b == l0+16 {
		goto n
	}
	I = 0
	g = *(*int32)(unsafe.Add(a, _consts[59]))
	if g == I {
		goto a
	}
	if b&15 != 0 {
		goto d
	}
	if uint32(b) < uint32(g) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[77]))
	o = int32(uint32(b) >> 5)
	p = J + o&134217472 + o&224
	ag = *(*int64)(unsafe.Add(a, uint32(p)))
	C = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(b)>>4))) % 64)
	if ag&C == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if ah&C != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[78]))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(b+n)>>9)))) = uint8(L)
	return
c:
	f = c
	e = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
i:
	if base.F64_ge(d, float64(0)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
o:
	af = Fn9997(m, d)
	a = m.M
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	f = H
	e = af
	goto e
j:
	A = 9221120237041090560
	goto k
l:
	B = -2243003720663040
	goto m
a:
	return
n:
	ab = 0
	v = *(*int32)(unsafe.Add(a, _consts[59]))
	if v == ab {
		goto a
	}
	if uint32(l0) < uint32(v) {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, _consts[77]))
	w = int32(uint32(l0) >> 5)
	x = ac + w&134217472 + w&224
	ak = *(*int64)(unsafe.Add(a, uint32(x)))
	al = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if ak&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&(al^-1) == 0 {
		goto a
	}
p:
	ad = *(*int32)(unsafe.Add(a, _consts[78]))
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(l0)>>9)))) = uint8(ae)
	goto a
d:
	if l0 == 0 {
		goto a
	}
	q = int32(uint32(l0) >> 4)
	if uint32(l0) < uint32(g) {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, _consts[77]))
	r = int32(uint32(l0) >> 5)
	s = N + r&134217472 + r&224
	ai = *(*int64)(unsafe.Add(a, uint32(s)))
	aj = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if ai&(int64(1)<<(uint(base.I64_extend_i32_u(q))%64))&(aj^-1) == 0 {
		goto r
	}
q:
	O = *(*int32)(unsafe.Add(a, _consts[78]))
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(l0)>>9)))) = uint8(P)
r:
	Q = *(*int32)(unsafe.Add(a, _consts[64]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(Q+q))))
	if t == 72 {
		goto a
	}
	if t == 246 {
		goto a
	}
	R = 72
	S = *(*int32)(unsafe.Add(a, _consts[79]))
	h = int32(uint32(l0) >> 13)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+h))))
	switch T + -1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
b:
	return
f:
	aa = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(l0)>>4)))) = uint8(R)
	goto b
t:
	if l0&8191 != 0 {
		goto b
	}
	goto f
s:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[80]))
	i = V + h*12
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if W&8 == U {
		u = h
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	u = X
u:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	Z = base.I32_rem_u_s(l0-u<<13, Y)
	if Z == 0 {
		goto f
	}
	goto b
	goto b
}
